package download

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"filestorage/internal/domain"
	"filestorage/pkg/httpout"
	"filestorage/pkg/logger"
)

type archiveFiles []domain.FileMeta

func (a archiveFiles) ListArchiveFileMeta(_ context.Context, maxID, limit int64) ([]domain.FileMeta, error) {
	for index, file := range a {
		if file.ID() <= maxID {
			return a[index:min(int64(len(a)), int64(index)+limit)], nil
		}
	}
	return nil, nil
}

func TestArchiveStreamsAllBatchesWithDistinctEntryNames(t *testing.T) {
	t.Parallel()
	log := logger.NewWriter(io.Discard)
	storage := NewMockStorage(t)
	files := make(archiveFiles, 0, archiveBatchSize+1)
	for id := int64(archiveBatchSize + 1); id > 0; id-- {
		data := fmt.Sprint(id)
		file, err := domain.RestoreFileMeta(id, domain.FileMetaInput{
			OriginalName: "отчёт.txt",
			StoredName:   uuid.New(),
			Size:         int64(len(data)),
			MIMEType:     "text/plain",
			UploadedAt:   time.Now(),
			State:        domain.FileLoaded,
		})
		require.NoError(t, err)
		files = append(files, file)
		storage.EXPECT().Open(file.StoredName()).Return(&recordingReader{Reader: strings.NewReader(data)}, nil).Once()
	}

	response := httptest.NewRecorder()
	route := ArchiveRoute(NewArchive(files, storage), httpout.NewResponder(log), log)
	route.Handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/files/archive", nil))
	require.Equal(t, http.StatusOK, response.Code)
	require.Equal(t, "application/zip", response.Header().Get("Content-Type"))
	require.Equal(t, `attachment; filename="files.zip"`, response.Header().Get("Content-Disposition"))

	archive, err := zip.NewReader(bytes.NewReader(response.Body.Bytes()), int64(response.Body.Len()))
	require.NoError(t, err)
	require.Len(t, archive.File, len(files))
	for index, entry := range archive.File {
		id := files[index].ID()
		require.Equal(t, fmt.Sprintf("%d/отчёт.txt", id), entry.Name)
		content, err := entry.Open()
		require.NoError(t, err)
		data, err := io.ReadAll(content)
		require.NoError(t, content.Close())
		require.NoError(t, err)
		require.Equal(t, fmt.Sprint(id), string(data))
	}
}
