package postgres

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/url"
	"os"
	"testing"
	"time"

	sq "github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"filestorage/internal/domain"
	"filestorage/pkg/core"
	"filestorage/pkg/errs"
)

func testAttributes(t *testing.T, name uuid.UUID) domain.Attributes {
	t.Helper()
	attributes, err := domain.NewAttributes(domain.AttributesInput{
		OriginalName: "document.pdf",
		StoredName:   name,
		Size:         32,
		MIMEType:     "application/pdf",
		UploadedAt:   time.Date(2026, 5, 1, 9, 0, 0, 0, time.UTC),
	})
	require.NoError(t, err)
	return attributes
}

func integrationRepository(t *testing.T) *Repository {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL must point to a PostgreSQL database migrated with Goose")
	}
	repoURL, err := url.Parse(dsn)
	require.NoError(t, err)
	require.Contains(t, []string{"postgres", "postgresql"}, repoURL.Scheme)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()

	admin, err := pgx.Connect(ctx, dsn)
	require.NoError(t, err)
	var random [8]byte
	rand.Read(random[:])
	schema := "fss_test_" + hex.EncodeToString(random[:])
	schemaSQL := pgx.Identifier{schema}.Sanitize()
	created := false
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		var dropErr error
		if created {
			_, dropErr = admin.Exec(ctx, "DROP SCHEMA "+schemaSQL+" CASCADE")
		}
		if err := errors.Join(dropErr, admin.Close(ctx)); err != nil {
			t.Errorf("clean up test schema: %v", err)
		}
	})

	_, err = admin.Exec(ctx, "CREATE SCHEMA "+schemaSQL)
	require.NoError(t, err)
	created = true
	_, err = admin.Exec(ctx, "CREATE TABLE "+schemaSQL+".file_metadata (LIKE public.file_metadata INCLUDING ALL)")
	require.NoError(t, err)
	_, err = admin.Exec(ctx, "CREATE TABLE "+schemaSQL+".file_jobs (LIKE public.file_jobs INCLUDING ALL)")
	require.NoError(t, err)

	// Set the path for every connection opened by the repository pool.
	query := repoURL.Query()
	query.Set("search_path", schema)
	repoURL.RawQuery = query.Encode()
	repo, err := New(ctx, Config{ConnectionString: repoURL.String(), Timeout: 5 * time.Second})
	require.NoError(t, err)
	t.Cleanup(repo.Close)
	return repo
}

func TestRepositoryFileLifecycle(t *testing.T) {
	t.Parallel()
	repo := integrationRepository(t)
	ctx := t.Context()
	first, second := testAttributes(t, uuid.New()), testAttributes(t, uuid.New())
	ids := []uuid.UUID{first.StoredName(), second.StoredName()}
	require.NoError(t, repo.ReserveUploads(ctx, ids))
	accepted, err := repo.ActivateUploads(ctx, []domain.Attributes{first, second})
	require.NoError(t, err)
	require.Len(t, accepted, 2)
	_, err = repo.GetFileByID(ctx, accepted[0].ID())
	require.ErrorIs(t, err, errs.NotFound)

	jobs, err := repo.ClaimFileJobs(ctx, 10)
	require.NoError(t, err)
	require.Len(t, jobs, 2)
	for _, job := range jobs {
		require.Equal(t, domain.PublishUpload, job.Operation)
		require.NoError(t, repo.CompleteFileJob(ctx, job))
	}
	filter := domain.FileQuery{
		Sort: domain.SortFileName, NameContains: "DOCUMENT", MIMEType: "application/pdf",
	}
	files, err := repo.ListFiles(ctx, filter, core.PageLimit(1))
	require.NoError(t, err)
	require.Len(t, files, 1)
	filter.Offset = 1
	next, err := repo.ListFiles(ctx, filter, core.PageLimit(1))
	require.NoError(t, err)
	require.Len(t, next, 1)
	require.NotEqual(t, files[0].ID(), next[0].ID())

	fileIDs := []domain.FileID{accepted[0].ID(), accepted[1].ID(), 999}
	require.NoError(t, repo.DeleteFiles(ctx, fileIDs))
	require.ErrorIs(t, repo.DeleteFiles(ctx, fileIDs), errs.NotFound)
	_, err = repo.GetFileByID(ctx, accepted[0].ID())
	require.ErrorIs(t, err, errs.NotFound)
	jobs, err = repo.ClaimFileJobs(ctx, 10)
	require.NoError(t, err)
	require.Len(t, jobs, 2)
	for _, job := range jobs {
		require.Equal(t, domain.RemoveContent, job.Operation)
		require.NoError(t, repo.CompleteFileJob(ctx, job))
	}
}

func TestActivationRollbackKeepsStagingJobs(t *testing.T) {
	t.Parallel()
	repo := integrationRepository(t)
	ctx := t.Context()
	require.NoError(t, repo.pool.Execx(ctx, sq.Expr("ALTER TABLE file_metadata ADD CHECK (file_size < 10)")))
	file := testAttributes(t, uuid.New())
	ids := []uuid.UUID{file.StoredName()}
	require.NoError(t, repo.ReserveUploads(ctx, ids))
	_, err := repo.ActivateUploads(ctx, []domain.Attributes{file})
	require.Error(t, err)
	require.NoError(t, repo.ExpireUploads(ctx, ids))
	jobs, err := repo.ClaimFileJobs(ctx, 10)
	require.NoError(t, err)
	require.Len(t, jobs, 1)
	require.Equal(t, domain.StageUpload, jobs[0].Operation)
}

func TestJobLeaseAndStaleAcknowledgement(t *testing.T) {
	t.Parallel()
	repo := integrationRepository(t)
	ctx := t.Context()
	file := testAttributes(t, uuid.New())
	require.NoError(t, repo.ReserveUploads(ctx, []uuid.UUID{file.StoredName()}))
	accepted, err := repo.ActivateUploads(ctx, []domain.Attributes{file})
	require.NoError(t, err)
	jobs, err := repo.ClaimFileJobs(ctx, 1)
	require.NoError(t, err)
	require.Len(t, jobs, 1)
	old := jobs[0]

	jobs, err = repo.ClaimFileJobs(ctx, 1)
	require.NoError(t, err)
	require.Empty(t, jobs)
	require.NoError(t, repo.pool.Execx(ctx, sq.Expr("UPDATE file_jobs SET available_at = now()")))
	jobs, err = repo.ClaimFileJobs(ctx, 1)
	require.NoError(t, err)
	require.Len(t, jobs, 1)
	require.NotEqual(t, old.Token, jobs[0].Token)
	require.NoError(t, repo.CompleteFileJob(ctx, old))
	_, err = repo.GetFileByID(ctx, accepted[0].ID())
	require.ErrorIs(t, err, errs.NotFound)

	// Delete replaces the leased publication job. Its old worker cannot make metadata visible.
	require.NoError(t, repo.DeleteFiles(ctx, []domain.FileID{accepted[0].ID()}))
	require.NoError(t, repo.CompleteFileJob(ctx, jobs[0]))
	jobs, err = repo.ClaimFileJobs(ctx, 1)
	require.NoError(t, err)
	require.Len(t, jobs, 1)
	require.Equal(t, domain.RemoveContent, jobs[0].Operation)
}

func TestFileRowPanicsOnInvalidPersistedFile(t *testing.T) {
	t.Parallel()
	row := fileRow{
		ID: 1, OriginalName: "document.pdf", StoredName: uuid.New(),
		Size: 1, MIMEType: "invalid", UploadedAt: time.Now(),
	}
	require.Panics(t, func() { row.toDomain() })
}

func TestDeleteRollsBackWhenJobInsertFails(t *testing.T) {
	t.Parallel()
	repo := integrationRepository(t)
	ctx := t.Context()
	file := testAttributes(t, uuid.New())
	require.NoError(t, repo.ReserveUploads(ctx, []uuid.UUID{file.StoredName()}))
	accepted, err := repo.ActivateUploads(ctx, []domain.Attributes{file})
	require.NoError(t, err)
	jobs, err := repo.ClaimFileJobs(ctx, 1)
	require.NoError(t, err)
	require.Len(t, jobs, 1)
	require.NoError(t, repo.CompleteFileJob(ctx, jobs[0]))
	require.NoError(t, repo.pool.Execx(ctx, sq.Expr("ALTER TABLE file_jobs ADD CHECK (operation <> 'delete')")))

	id := accepted[0].ID()
	require.Error(t, repo.DeleteFiles(ctx, []domain.FileID{id}))
	saved, err := repo.GetFileByID(ctx, id)
	require.NoError(t, err)
	require.Equal(t, accepted[0], saved)
}

func TestConcurrentWorkersClaimDistinctJobs(t *testing.T) {
	t.Parallel()
	repo := integrationRepository(t)
	ctx := t.Context()
	ids := []uuid.UUID{uuid.New(), uuid.New()}
	require.NoError(t, repo.ReserveUploads(ctx, ids))
	require.NoError(t, repo.ExpireUploads(ctx, ids))

	type result struct {
		jobs []domain.FileJob
		err  error
	}
	start := make(chan struct{})
	results := make(chan result, 2)
	for range 2 {
		go func() {
			<-start
			jobs, err := repo.ClaimFileJobs(ctx, 1)
			results <- result{jobs: jobs, err: err}
		}()
	}
	close(start)
	first, second := <-results, <-results
	require.NoError(t, first.err)
	require.NoError(t, second.err)
	require.Len(t, first.jobs, 1)
	require.Len(t, second.jobs, 1)
	require.ElementsMatch(t, ids, []uuid.UUID{first.jobs[0].StorageID, second.jobs[0].StorageID})
}
