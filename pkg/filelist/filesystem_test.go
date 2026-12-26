package filelist

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/moov-io/ach-web-viewer/pkg/service"
	"github.com/stretchr/testify/require"
)

func TestFilesystemGetFileJail(t *testing.T) {
	ach, err := os.ReadFile(filepath.Join("..", "..", "testdata", "ppd-debit.ach"))
	require.NoError(t, err)

	dir := t.TempDir()
	root := filepath.Join(dir, "ach")
	require.NoError(t, os.Mkdir(root, 0750))
	require.NoError(t, os.WriteFile(filepath.Join(root, "ppd-debit.ach"), ach, 0600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "secret.txt"), []byte("pwn"), 0600))

	t.Chdir(dir)

	ls, err := newFilesystemLister("src", &service.FilesystemConfig{Paths: []string{"ach"}})
	require.NoError(t, err)

	f, err := ls.GetFile(context.Background(), filepath.Join("ach", "ppd-debit.ach"))
	require.NoError(t, err)
	require.Equal(t, "ppd-debit.ach", f.Name)

	_, err = ls.GetFile(context.Background(), "secret.txt")
	require.EqualError(t, err, "invalid path")

	_, err = ls.GetFile(context.Background(), "../secret.txt")
	require.EqualError(t, err, "invalid path")

	_, err = ls.GetFile(context.Background(), "/etc/passwd")
	require.EqualError(t, err, "invalid path")
}

func TestFilesystemGetFileAbsoluteRoot(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("absolute paths with a leading slash are not used on windows")
	}

	ach, err := os.ReadFile(filepath.Join("..", "..", "testdata", "ppd-debit.ach"))
	require.NoError(t, err)

	dir, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)

	root := filepath.Join(dir, "inbound")
	require.NoError(t, os.Mkdir(root, 0750))
	require.NoError(t, os.WriteFile(filepath.Join(root, "ppd-debit.ach"), ach, 0600))

	// A directory with the same name prefix as the root is not inside the root
	sibling := filepath.Join(dir, "inbound-other")
	require.NoError(t, os.Mkdir(sibling, 0750))
	require.NoError(t, os.WriteFile(filepath.Join(sibling, "ppd-debit.ach"), ach, 0600))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "secret.txt"), []byte("pwn"), 0600))

	ls, err := newFilesystemLister("src", &service.FilesystemConfig{Paths: []string{root + "/"}})
	require.NoError(t, err)

	files, err := ls.GetFiles(context.Background(), ListOpts{
		StartDate: time.Now().Add(-time.Hour),
		EndDate:   time.Now().Add(time.Hour),
	})
	require.NoError(t, err)
	require.Len(t, files.Files, 1)

	// The path from the list is read back with the leading slash removed by the web UI
	listed := files.Files[0].StoragePath + files.Files[0].Name
	for _, path := range []string{listed, strings.TrimPrefix(listed, "/")} {
		f, err := ls.GetFile(context.Background(), path)
		require.NoError(t, err, path)
		require.Equal(t, "ppd-debit.ach", f.Name)
		require.True(t, f.HasContents())
	}

	for _, path := range []string{
		filepath.Join(sibling, "ppd-debit.ach"),
		strings.TrimPrefix(filepath.Join(sibling, "ppd-debit.ach"), "/"),
		filepath.Join(dir, "secret.txt"),
		strings.TrimPrefix(filepath.Join(dir, "secret.txt"), "/"),
		filepath.Join(root, "..", "secret.txt"),
		"/etc/passwd",
		"etc/passwd",
	} {
		_, err = ls.GetFile(context.Background(), path)
		require.ErrorIs(t, err, ErrInvalidPath, path)
	}

	// A file inside the root that does not exist reports that it is missing
	_, err = ls.GetFile(context.Background(), filepath.Join(root, "missing.ach"))
	require.ErrorIs(t, err, fs.ErrNotExist)
}

func TestFilesystemGetFilesSizeAndSkippedFiles(t *testing.T) {
	ach, err := os.ReadFile(filepath.Join("..", "..", "testdata", "ppd-debit.ach"))
	require.NoError(t, err)

	root := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(root, "ppd-debit.ach"), ach, 0600))
	require.NoError(t, os.WriteFile(filepath.Join(root, "REPORT.ACK"), []byte("ack"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(root, ".placeholder"), []byte("keep"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(root, "notes.md"), []byte("notes"), 0600))
	require.NoError(t, os.WriteFile(filepath.Join(root, "noextension"), []byte("none"), 0600))
	require.NoError(t, os.Mkdir(filepath.Join(root, ".hidden"), 0750))
	require.NoError(t, os.WriteFile(filepath.Join(root, ".hidden", "hidden.ach"), ach, 0600))

	ls, err := newFilesystemLister("src", &service.FilesystemConfig{Paths: []string{root}})
	require.NoError(t, err)

	files, err := ls.GetFiles(context.Background(), ListOpts{
		StartDate: time.Now().Add(-time.Hour),
		EndDate:   time.Now().Add(time.Hour),
	})
	require.NoError(t, err)

	sizes := make(map[string]int64)
	for _, f := range files.Files {
		sizes[f.Name] = f.Size
	}
	require.Equal(t, map[string]int64{
		"ppd-debit.ach": int64(len(ach)),
		"REPORT.ACK":    3,
	}, sizes)
}

func TestFilesystemGetFilesMissingDirectory(t *testing.T) {
	ls, err := newFilesystemLister("src", &service.FilesystemConfig{Paths: []string{filepath.Join(t.TempDir(), "missing")}})
	require.NoError(t, err)

	files, err := ls.GetFiles(context.Background(), ListOpts{
		StartDate: time.Now().Add(-time.Hour),
		EndDate:   time.Now().Add(time.Hour),
	})
	require.NoError(t, err)
	require.Empty(t, files.Files)
}

func TestFilesystemGetFilesHiddenRoot(t *testing.T) {
	ach, err := os.ReadFile(filepath.Join("..", "..", "testdata", "ppd-debit.ach"))
	require.NoError(t, err)

	root := filepath.Join(t.TempDir(), ".ach")
	require.NoError(t, os.Mkdir(root, 0750))
	require.NoError(t, os.WriteFile(filepath.Join(root, "ppd-debit.ach"), ach, 0600))

	ls, err := newFilesystemLister("src", &service.FilesystemConfig{Paths: []string{root}})
	require.NoError(t, err)

	files, err := ls.GetFiles(context.Background(), ListOpts{
		StartDate: time.Now().Add(-time.Hour),
		EndDate:   time.Now().Add(time.Hour),
	})
	require.NoError(t, err)
	require.Len(t, files.Files, 1)
}
