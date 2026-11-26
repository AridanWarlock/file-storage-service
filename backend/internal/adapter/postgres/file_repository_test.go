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

	"github.com/jackc/pgx/v5"
	"github.com/stretchr/testify/require"

	"file-storage-service/internal/domain"
	"file-storage-service/pkg/core"
	"file-storage-service/pkg/errs"
	"file-storage-service/pkg/postgres"
)

func TestRepositoryFileLifecycle(t *testing.T) {
	t.Parallel()
	repo := integrationRepository(t)
	ctx := t.Context()

	first := testAttributes(t, "00000000000000000000000000000001")
	second := testAttributes(t, "00000000000000000000000000000002")

	initial, err := repo.ListFiles(ctx, nil, nil)
	require.NoError(t, err)
	require.Empty(t, initial)

	_, err = repo.AddFiles(ctx, []domain.Attributes{first, first})
	require.Error(t, err, "duplicate stored names violate the database constraint")
	files, err := repo.ListFiles(ctx, nil, nil)
	require.NoError(t, err)
	require.Empty(t, files, "the preceding insert in the rejected batch must roll back")

	created, err := repo.AddFiles(ctx, []domain.Attributes{first, second})
	require.NoError(t, err)
	require.Len(t, created, 2)
	require.Equal(t, first, created[0].Attributes())
	require.Equal(t, second, created[1].Attributes())

	afterID := created[0].ID()
	limit := core.PageLimit(1)
	page, err := repo.ListFiles(ctx, &afterID, &limit)
	require.NoError(t, err)
	require.Equal(t, created[1:], page)

	found, err := repo.FindFiles(ctx, []domain.FileID{created[1].ID()})
	require.NoError(t, err)
	require.Equal(t, created[1:], found)

	removed := created[0].ID()
	require.NoError(t, repo.DeleteFileMetadata(ctx, removed))
	require.NoError(t, repo.DeleteFileMetadata(ctx, removed), "deletion is safe to repeat")
	_, err = repo.FindFile(ctx, removed)
	require.ErrorIs(t, err, errs.NotFound)
}

func TestFileRowPanicsOnInvalidPersistedFile(t *testing.T) {
	t.Parallel()
	row := fileRow{
		id:           1,
		originalName: "document.pdf",
		storedName:   "00000000000000000000000000000001",
		size:         1,
		mimeType:     "invalid",
		uploadedAt:   time.Now(),
	}
	require.Panics(t, func() { row.file() })
}

func testAttributes(t *testing.T, name domain.StoredName) domain.Attributes {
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

	// Set the path for every connection opened by the repository pool.
	query := repoURL.Query()
	query.Set("search_path", schema)
	repoURL.RawQuery = query.Encode()
	db, err := postgres.New(ctx, repoURL.String(), 5*time.Second)
	require.NoError(t, err)
	t.Cleanup(db.Close)
	return New(db)
}
