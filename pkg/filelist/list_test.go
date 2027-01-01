package filelist

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/moov-io/ach-web-viewer/pkg/service"
	"github.com/stretchr/testify/require"
	_ "gocloud.dev/blob/fileblob"
)

func TestNewListers_NoSources(t *testing.T) {
	for _, sources := range []service.Sources{nil, {}} {
		listers, err := NewListers(sources)
		require.ErrorIs(t, err, ErrNoSources)
		require.Empty(t, listers)
	}
}

func TestNewListers(t *testing.T) {
	listers, err := NewListers(service.Sources{
		{ID: "one", Filesystem: &service.FilesystemConfig{Paths: []string{"."}}},
		{ID: "two", Filesystem: &service.FilesystemConfig{Paths: []string{"."}}},
	})
	require.NoError(t, err)
	require.Len(t, listers, 2)
}

func TestListers_SourceLabels(t *testing.T) {
	const name = "ppd-debit.ach"
	contents, err := os.ReadFile(filepath.Join("..", "..", "testdata", name))
	require.NoError(t, err)
	t.Chdir(t.TempDir())
	require.NoError(t, os.WriteFile(name, contents, 0600))

	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/shards/test/files":
			fmt.Fprintf(w, `{"files":[{"filename":%q}]}`, name)
		case "/shards/test/files/" + name:
			fmt.Fprintf(w, `{"filename":%q,"contentsBase64":%q}`, name, base64.StdEncoding.EncodeToString(contents))
		default:
			http.NotFound(w, r)
		}
	}))
	defer gateway.Close()

	sources := service.Sources{
		{
			ID:         "local",
			Labels:     map[string]string{"status": "pending"},
			Filesystem: &service.FilesystemConfig{Paths: []string{"."}},
		},
		{
			ID:     "bucket",
			Labels: map[string]string{"status": "uploaded"},
			Bucket: &service.BucketConfig{URL: "file://./.", Paths: []string{""}},
		},
		{
			ID:         "gateway",
			Labels:     map[string]string{"status": "sent"},
			ACHGateway: &service.ACHGatewayConfig{Endpoint: gateway.URL, Shards: []string{"test"}},
		},
	}
	listers, err := NewListers(sources)
	require.NoError(t, err)
	listed, err := listers.GetFiles(t.Context(), DefaultListOptions(time.Now()))
	require.NoError(t, err)
	for _, src := range sources {
		t.Run(src.ID, func(t *testing.T) {
			files := listed[src.ID].Files
			require.Len(t, files, 1)
			f := files[0]
			require.False(t, f.HasContents())
			require.Equal(t, src.Labels, f.Labels)
			require.Equal(t, src.Labels, f.Metadata())

			f.Labels["status"] = "changed"
			opened, err := listers.GetFile(t.Context(), src.ID, f.StoragePath+f.Name)
			require.NoError(t, err)
			require.True(t, opened.HasContents())
			require.NotEqual(t, "changed", opened.Labels["status"])
			require.Equal(t, src.Labels, opened.Metadata())
		})
	}
}

func TestFile_Metadata(t *testing.T) {
	var f *File
	require.Nil(t, f.Metadata())
	f = &File{}
	require.Nil(t, f.Metadata())

	f.Labels = map[string]string{"status": "pending", "Entries": "unknown"}
	f.Document = &TextReport{Meta: map[string]string{"Entries": "2"}}
	require.Equal(t, map[string]string{"status": "pending", "Entries": "2"}, f.Metadata())
	require.Equal(t, "unknown", f.Labels["Entries"])
	require.NotContains(t, f.Document.Metadata(), "status")
}
