package web

import (
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/moov-io/ach-web-viewer/pkg/filelist"
	"github.com/moov-io/ach-web-viewer/pkg/service"
	"github.com/moov-io/base/log"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/require"
)

func TestDescribeFileError(t *testing.T) {
	cases := []struct {
		name   string
		file   *filelist.File
		err    error
		status int
		text   string
	}{
		{"none", nil, nil, http.StatusOK, "file not found"},
		{"invalid path", nil, filelist.ErrInvalidPath, http.StatusBadRequest, "invalid path"},
		{"source", nil, fmt.Errorf("%w: sourceID=x", filelist.ErrSourceNotFound), http.StatusNotFound, "source not found"},
		{"missing", nil, fmt.Errorf("problem opening /secret/dir/a.ach: %w", fs.ErrNotExist), http.StatusNotFound, "file not found"},
		{"permission", nil, fmt.Errorf("problem opening a.ach: %w", fs.ErrPermission), http.StatusInternalServerError, "permission denied"},
		{"parse", &filelist.File{}, errors.New("bad record"), http.StatusInternalServerError, "unable to parse the file: bad record"},
		{"other", nil, errors.New("bucket secret details"), http.StatusInternalServerError, "check the server log"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, text := describeFileError(tc.file, tc.err)
			require.Equal(t, tc.status, status)
			require.Contains(t, text, tc.text)
			// Paths and storage details stay in the log
			require.NotContains(t, text, "/secret/dir")
			require.NotContains(t, text, "bucket secret details")
		})
	}
}

func TestMetadata_SourceLabels(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.yml")
	require.NoError(t, os.WriteFile(path, []byte(`ACHWebViewer:
  Sources:
    - id: inbound
      labels:
        Entries: "unknown"
        File Size: "unknown"
        status: pending
`), 0600))
	t.Setenv("APP_CONFIG", path)
	cfg, err := service.LoadConfig(log.NewNopLogger())
	require.NoError(t, err)
	require.Len(t, cfg.Sources, 1)
	file := &filelist.File{
		Labels:   cfg.Sources[0].Labels,
		Document: &filelist.TextReport{Meta: map[string]string{"Entries": "1"}},
	}
	meta := setMetadata(file)
	require.Equal(t, "1", meta["Entries"])
	require.Equal(t, "0.0 KBs", meta["File Size"])
	require.Equal(t, "pending", meta["status"])
	require.NotContains(t, meta, "entries")
	require.NotContains(t, meta, "file size")
	require.Equal(t, "unknown", file.Labels["entries"])
}

func TestGetFile_AbsoluteSource(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("absolute paths with a leading slash are not used on windows")
	}

	ach, err := os.ReadFile(filepath.Join("..", "..", "testdata", "ppd-debit.ach"))
	require.NoError(t, err)

	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(root, "ppd-debit.ach"), ach, 0600))

	env := &service.Environment{
		Logger:       log.NewNopLogger(),
		Config:       &service.Config{},
		PublicRouter: mux.NewRouter(),
	}
	listers, err := filelist.NewListers(service.Sources{
		{ID: "odfi", Labels: map[string]string{"status": "pending"}, Filesystem: &service.FilesystemConfig{Paths: []string{root + "/"}}},
	})
	require.NoError(t, err)
	AppendRoutes(env, listers, "")

	get := func(path string) (int, string) {
		req := httptest.NewRequest("GET", path, nil)
		w := httptest.NewRecorder()
		env.PublicRouter.ServeHTTP(w, req)
		return w.Code, w.Body.String()
	}

	// List the file and follow the link
	code, body := get("/?startDate=2000-01-01")
	require.Equal(t, http.StatusOK, code)
	link := "sources/odfi" + root + "/ppd-debit.ach"
	require.Contains(t, body, `href="`+link+`"`)
	require.Contains(t, body, "status=pending")

	// The leading slash of the root is gone from the link, the same as in a browser
	code, body = get("/" + link)
	require.Equal(t, http.StatusOK, code)
	require.NotContains(t, body, "file not found")
	require.Contains(t, body, "ppd-debit.ach")
	require.Contains(t, body, "<td>pending</td>")

	// Files outside of the source and missing files show the reason
	code, body = get("/sources/odfi/etc/passwd")
	require.Equal(t, http.StatusBadRequest, code)
	require.Contains(t, body, "invalid path")

	code, body = get("/sources/odfi" + root + "/missing.ach")
	require.Equal(t, http.StatusNotFound, code)
	require.Contains(t, body, "file not found")
	require.False(t, strings.Contains(body, root+"/missing.ach"), "server path is not shown")

	code, body = get("/sources/unknown/a.ach")
	require.Equal(t, http.StatusNotFound, code)
	require.Contains(t, body, "source not found")
}

func TestGetFile_ReturnCodeHover(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("absolute paths with a leading slash are not used on windows")
	}

	ach, err := os.ReadFile(filepath.Join("..", "..", "testdata", "return-WEB.ach"))
	require.NoError(t, err)

	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(root, "return-WEB.ach"), ach, 0600))

	env := &service.Environment{
		Logger:       log.NewNopLogger(),
		Config:       &service.Config{},
		PublicRouter: mux.NewRouter(),
	}
	listers, err := filelist.NewListers(service.Sources{
		{ID: "odfi", Filesystem: &service.FilesystemConfig{Paths: []string{root + "/"}}},
	})
	require.NoError(t, err)
	AppendRoutes(env, listers, "")

	req := httptest.NewRequest("GET", "/sources/odfi"+root+"/return-WEB.ach", nil)
	w := httptest.NewRecorder()
	env.PublicRouter.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)
	body := w.Body.String()

	require.Contains(t, body, `<span class="ach-code" title="Insufficient Funds:`)
	require.Contains(t, body, ">R01</span>")
	require.NotContains(t, body, "&lt;span")
	require.Contains(t, body, `class="ach-code"`)
}

func TestListFiles_InvalidDate(t *testing.T) {
	env := &service.Environment{
		Logger:       log.NewNopLogger(),
		Config:       &service.Config{},
		PublicRouter: mux.NewRouter(),
	}
	listers, err := filelist.NewListers(service.Sources{
		{ID: "testdata", Filesystem: &service.FilesystemConfig{Paths: []string{"../../testdata/"}}},
	})
	require.NoError(t, err)
	AppendRoutes(env, listers, "")

	for _, query := range []string{"?startDate=bad", "?endDate=2026-13-01", "?startDate=01-02-2026"} {
		req := httptest.NewRequest("GET", "/"+query, nil)
		w := httptest.NewRecorder()
		env.PublicRouter.ServeHTTP(w, req)
		require.Equal(t, http.StatusBadRequest, w.Code, query)
		require.Contains(t, w.Body.String(), "invalid startDate or endDate", query)
		require.NotContains(t, w.Body.String(), "ACH file viewer", query)
	}
}

func TestListFiles_CleanPath(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	ach, err := os.ReadFile(filepath.Join("..", "..", "testdata", "ppd-debit.ach"))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(root, "ppd-debit.ach"), ach, 0600))

	env := &service.Environment{
		Logger:       log.NewNopLogger(),
		Config:       &service.Config{},
		PublicRouter: mux.NewRouter(),
	}
	listers, err := filelist.NewListers(service.Sources{
		{ID: "data", Filesystem: &service.FilesystemConfig{Paths: []string{root}}},
	})
	require.NoError(t, err)
	AppendRoutes(env, listers, "")

	req := httptest.NewRequest("GET", "/?startDate=2000-01-01", nil)
	w := httptest.NewRecorder()
	env.PublicRouter.ServeHTTP(w, req)
	require.Equal(t, http.StatusOK, w.Code)

	shown := filepath.ToSlash(filepath.Clean(root)) + "/"
	require.Contains(t, w.Body.String(), `<span class="clean-path">`+shown+`</span>`)
	require.NotContains(t, w.Body.String(), `<span class="clean-path">/data`)
}

func TestCleanPath(t *testing.T) {
	require.Equal(t, "/data/", cleanPath("/data/"))
	require.Equal(t, "testdata/fedach/", cleanPath("testdata/fedach/"))
	require.Equal(t, "/", cleanPath(""))
	require.Equal(t, "/", cleanPath("/"))
}
