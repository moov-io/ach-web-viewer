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
		{ID: "odfi", Filesystem: &service.FilesystemConfig{Paths: []string{root + "/"}}},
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

	// The leading slash of the root is gone from the link, the same as in a browser
	code, body = get("/" + link)
	require.Equal(t, http.StatusOK, code)
	require.NotContains(t, body, "file not found")
	require.Contains(t, body, "ppd-debit.ach")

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

func TestGetFile_ExplainsReturnCodes(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	for _, name := range []string{"return-WEB.ach", "ppd-debit.ach"} {
		bs, err := os.ReadFile(filepath.Join("..", "..", "testdata", name))
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(filepath.Join(root, name), bs, 0600))
	}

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

	get := func(name string) string {
		req := httptest.NewRequest("GET", "/sources/odfi"+root+"/"+name, nil)
		w := httptest.NewRecorder()
		env.PublicRouter.ServeHTTP(w, req)
		require.Equal(t, http.StatusOK, w.Code)
		return w.Body.String()
	}

	body := get("return-WEB.ach")
	require.Contains(t, body, `<td class="metadata-key">Return R01</td>`)
	require.Contains(t, body, "Insufficient Funds: Available balance is not sufficient")
	require.Contains(t, body, "Return R03")

	body = get("ppd-debit.ach")
	require.NotContains(t, body, `metadata-key">Return `)
	require.NotContains(t, body, `metadata-key">Correction `)
}
