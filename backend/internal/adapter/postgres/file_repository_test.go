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

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"filestorage/internal/adapter/postgres/queries"
	"filestorage/internal/domain"
	"filestorage/pkg/core"
	"filestorage/pkg/errs"
	"filestorage/pkg/postgres/poolx"
)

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
	pool, err := poolx.New(ctx, poolx.Config{ConnectionString: repoURL.String(), Timeout: 5 * time.Second})
	require.NoError(t, err)
	t.Cleanup(pool.Close)
	return &Repository{pool: pool, queries: queries.New(pool)}
}

func TestFileStatesAndOffsetPagination(t *testing.T) {
	t.Parallel()
	repo := integrationRepository(t)
	ctx := t.Context()
	now := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	first := insertFileMeta(t, repo, domain.FileMetaInput{
		OriginalName: "report.txt",
		StoredName:   uuid.New(),
		Size:         5,
		MIMEType:     "text/plain",
		UploadedAt:   now,
		State:        domain.FileUploading,
	})
	_, err := repo.GetFileMetaByID(ctx, first.ID())
	require.ErrorIs(t, err, errs.NotFound)
	require.NoError(t, repo.MarkFileLoaded(ctx, first.StoredName()))

	second := insertFileMeta(t, repo, domain.FileMetaInput{
		OriginalName: "report.txt",
		StoredName:   uuid.New(),
		Size:         5,
		MIMEType:     "text/plain",
		UploadedAt:   now,
		State:        domain.FileLoaded,
	})
	for _, sort := range []domain.FileSort{domain.FileSortName, domain.FileSortSize, domain.FileSortUploadDate} {
		for _, order := range []core.Order{core.Asc, core.Desc} {
			q := domain.FileQuery{
				Sort: sort, Order: order,
				Filter: domain.FileQueryFilter{NameContains: "REPORT", MIMEType: "text/plain"},
			}
			page, total := testPage(t, repo, q, 0)
			require.Len(t, page, 1)
			require.EqualValues(t, 2, total)
			next, total := testPage(t, repo, q, 1)
			require.Len(t, next, 1)
			require.EqualValues(t, 2, total)
			last, total := testPage(t, repo, q, 100)
			require.Empty(t, last)
			require.EqualValues(t, 2, total)
			require.ElementsMatch(t, []int64{first.ID(), second.ID()}, []int64{page[0].ID(), next[0].ID()})
			if order == core.Asc {
				require.Equal(t, first.ID(), page[0].ID())
			} else {
				require.Equal(t, second.ID(), page[0].ID())
			}
		}
	}

	_, err = repo.pool.Exec(ctx, "ALTER TABLE file_jobs ADD CONSTRAINT reject_test_deletes CHECK (operation <> 'delete')")
	require.NoError(t, err)
	ids := []int64{first.ID(), second.ID(), 999999}
	_, err = repo.ScheduleFileRemovals(ctx, ids)
	require.Error(t, err)
	saved, err := repo.GetFileMetaByID(ctx, first.ID())
	require.NoError(t, err)
	require.Equal(t, domain.FileLoaded, saved.State())

	_, err = repo.pool.Exec(ctx, "ALTER TABLE file_jobs DROP CONSTRAINT reject_test_deletes")
	require.NoError(t, err)
	scheduled, err := repo.ScheduleFileRemovals(ctx, ids)
	require.NoError(t, err)
	require.ElementsMatch(t, ids[:2], scheduled)
	_, err = repo.GetFileMetaByID(ctx, first.ID())
	require.ErrorIs(t, err, errs.NotFound)
	jobs, err := repo.ClaimFileJobs(ctx, 2)
	require.NoError(t, err)
	require.Len(t, jobs, 2)
	require.ElementsMatch(t, []uuid.UUID{first.StoredName(), second.StoredName()}, []uuid.UUID{
		jobs[0].StorageID(), jobs[1].StorageID(),
	})
	for _, job := range jobs {
		require.Equal(t, domain.FileRemoveContent, job.Operation())
	}

}

func TestFileMIMETypeSortAcrossPages(t *testing.T) {
	t.Parallel()
	repo := integrationRepository(t)
	now := time.Now()
	var ids []int64
	for _, mimeType := range []string{"text/plain", "application/json", "text/plain"} {
		file := insertFileMeta(t, repo, domain.FileMetaInput{
			OriginalName: "fixture",
			StoredName:   uuid.New(),
			Size:         1,
			MIMEType:     mimeType,
			UploadedAt:   now,
			State:        domain.FileLoaded,
		})
		ids = append(ids, file.ID())
	}

	for _, tc := range []struct {
		order core.Order
		want  []int64
	}{
		{order: core.Asc, want: []int64{ids[1], ids[0], ids[2]}},
		{order: core.Desc, want: []int64{ids[2], ids[0], ids[1]}},
	} {
		query := domain.FileQuery{Sort: domain.FileSortMIMEType, Order: tc.order}
		for offset, id := range tc.want {
			page, total := testPage(t, repo, query, core.PageOffset(offset))
			require.EqualValues(t, len(ids), total)
			require.Len(t, page, 1)
			require.Equal(t, id, page[0].ID())
		}
	}
}

func TestJobLeaseAndParallelClaims(t *testing.T) {
	t.Parallel()
	repo := integrationRepository(t)
	ctx := t.Context()
	ids := []uuid.UUID{uuid.New(), uuid.New()}
	require.NoError(t, repo.EnqueueFileJobs(ctx, testFileJobs(ids, domain.FileRecoverUpload)))
	type outcome struct {
		jobs []domain.FileJob
		err  error
	}
	start := make(chan struct{})
	done := make(chan outcome, 2)
	for range 2 {
		go func() {
			<-start
			jobs, err := repo.ClaimFileJobs(ctx, 1)
			done <- outcome{jobs: jobs, err: err}
		}()
	}
	close(start)
	a, b := <-done, <-done
	require.NoError(t, a.err)
	require.NoError(t, b.err)
	require.Len(t, a.jobs, 1)
	require.Len(t, b.jobs, 1)
	require.ElementsMatch(t, ids, []uuid.UUID{a.jobs[0].StorageID(), b.jobs[0].StorageID()})
	_, err := repo.pool.Exec(ctx, "UPDATE file_jobs SET available_at = now()")
	require.NoError(t, err)
	reclaimed, err := repo.ClaimFileJobs(ctx, 2)
	require.NoError(t, err)
	require.Len(t, reclaimed, 2)
	old := a.jobs[0]
	require.NoError(t, repo.InTransaction(ctx, func(ctx context.Context) error {
		owned, err := repo.LockFileJob(ctx, old.StorageID(), old.LeaseToken())
		require.NoError(t, err)
		require.False(t, owned)
		return nil
	}))
}

func TestFileRowPanicsOnInvalidPersistedFile(t *testing.T) {
	t.Parallel()
	row := queries.FileMetadatum{
		ID: 1, OriginalFileName: "document.pdf", StoredFileName: uuid.New(),
		FileSize: 1, MimeType: "invalid", UploadDate: time.Now(), State: string(domain.FileLoaded),
	}
	require.Panics(t, func() { toFileMeta(row) })
}

func testPage(t *testing.T, repo *Repository, q domain.FileQuery, offset core.PageOffset) ([]domain.FileMeta, int64) {
	t.Helper()
	page, err := core.NewPage(1, offset)
	require.NoError(t, err)
	files, total, err := repo.ListFileMeta(t.Context(), q, page)
	require.NoError(t, err)
	return files, total
}

func insertFileMeta(t *testing.T, repo *Repository, input domain.FileMetaInput) domain.FileMeta {
	t.Helper()
	file, err := domain.NewFileMeta(input)
	require.NoError(t, err)
	saved, err := repo.CreateFileMeta(t.Context(), file)
	require.NoError(t, err)
	return saved
}

func testFileJobs(ids []uuid.UUID, operation domain.FileOperation) []domain.FileJob {
	now := time.Now()
	jobs := make([]domain.FileJob, len(ids))
	for i, id := range ids {
		jobs[i] = domain.NewFileJob(domain.FileJobInput{StorageID: id, Operation: operation, AvailableAt: now})
	}
	return jobs
}
