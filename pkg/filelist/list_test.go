package filelist

import (
	"testing"

	"github.com/moov-io/ach-web-viewer/pkg/service"
	"github.com/stretchr/testify/require"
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
