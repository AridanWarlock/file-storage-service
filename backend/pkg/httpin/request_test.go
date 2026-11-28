package httpin

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestMultipartLimitIncludesEpilogue(t *testing.T) {
	t.Parallel()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("files", "one.txt")
	require.NoError(t, err)
	_, err = io.WriteString(part, "one")
	require.NoError(t, err)
	require.NoError(t, writer.Close())
	limit := int64(body.Len() + 128)
	body.WriteString(strings.Repeat("x", 8192))
	req := httptest.NewRequest(http.MethodPost, "/", &body)
	req.ContentLength = -1
	req.Header.Set("Content-Type", writer.FormDataContentType())
	reader, err := Multipart(httptest.NewRecorder(), req, limit)
	require.NoError(t, err)
	form, err := reader.ReadForm(1024)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, form.RemoveAll()) })
	_, err = io.Copy(io.Discard, req.Body)
	var maxBytes *http.MaxBytesError
	require.ErrorAs(t, err, &maxBytes)
	require.Equal(t, limit, maxBytes.Limit)
}
