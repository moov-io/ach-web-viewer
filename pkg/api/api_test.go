package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/moov-io/ach-web-viewer/pkg/filelist"
	"github.com/moov-io/ach-web-viewer/pkg/service"
	"github.com/moov-io/base/log"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/require"
)

func TestListFiles(t *testing.T) {
	router := mux.NewRouter()
	listers, err := filelist.NewListers(service.Sources{
		{ID: "testdata", Filesystem: &service.FilesystemConfig{Paths: []string{"../../testdata/"}}},
	})
	require.NoError(t, err)
	AppendRoutes(log.NewNopLogger(), router, listers)

	req := httptest.NewRequest("GET", "/files?startDate=2000-01-01", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	require.Equal(t, "application/json", w.Header().Get("Content-Type"))
	require.NotContains(t, w.Body.String(), `"Labels"`)

	var resp wrapper
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.NotEmpty(t, resp.Sources["testdata"].Files)
	for _, f := range resp.Sources["testdata"].Files {
		require.Greater(t, f.Size, int64(0), f.Name)
	}
}

func TestListFiles_SourceLabels(t *testing.T) {
	labels := map[string]string{"status": "pending", "region": "west"}
	listers, err := filelist.NewListers(service.Sources{
		{ID: "testdata", Labels: labels, Filesystem: &service.FilesystemConfig{Paths: []string{"../../testdata/"}}},
	})
	require.NoError(t, err)

	req := httptest.NewRequest("GET", "/files?startDate=2000-01-01", nil)
	w := httptest.NewRecorder()
	listFiles(log.NewNopLogger(), listers).ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	var resp wrapper
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.NotEmpty(t, resp.Sources["testdata"].Files)
	for _, f := range resp.Sources["testdata"].Files {
		require.Equal(t, labels, f.Labels)
	}
}

func TestListFiles_InvalidDate(t *testing.T) {
	router := mux.NewRouter()
	listers, err := filelist.NewListers(service.Sources{
		{ID: "testdata", Filesystem: &service.FilesystemConfig{Paths: []string{"../../testdata/"}}},
	})
	require.NoError(t, err)
	AppendRoutes(log.NewNopLogger(), router, listers)

	req := httptest.NewRequest("GET", "/files?startDate=bad", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	require.Equal(t, http.StatusBadRequest, w.Code)
	require.Equal(t, "application/json", w.Header().Get("Content-Type"))

	var resp map[string]string
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	require.Contains(t, resp["error"], "invalid startDate or endDate")
}
