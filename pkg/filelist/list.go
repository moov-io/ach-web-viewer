package filelist

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/moov-io/ach-web-viewer/pkg/service"
)

var (
	// ErrInvalidPath is returned when a requested file is not inside a configured source path.
	ErrInvalidPath = errors.New("invalid path")

	// ErrNoSources is returned when the configuration has no sources.
	ErrNoSources = errors.New("no sources are configured: set APP_CONFIG to a config file with ACHWebViewer.Sources")

	// ErrSourceNotFound is returned when a requested source ID is not configured.
	ErrSourceNotFound = errors.New("source not found")
)

type Files struct {
	SourceID   string
	SourceType string
	Files      []File
}

type File struct {
	Name        string
	StoragePath string
	Labels      map[string]string `json:",omitempty"`
	Document    Document

	CreatedAt time.Time
	Size      int64
}

func (f *File) HasContents() bool {
	return f != nil && f.Document != nil
}

func (f *File) Validate() error {
	if !f.HasContents() {
		return errMissingFile
	}
	return f.Document.Validate()
}

func (f *File) RecordCount() int64 {
	if f == nil || f.Document == nil {
		return 0
	}
	return f.Document.RecordCount()
}

// Metadata includes source labels even before the document is loaded.
// Document fields take precedence over labels regardless of case.
func (f *File) Metadata() map[string]string {
	if f == nil {
		return nil
	}
	if f.Document == nil {
		return maps.Clone(f.Labels)
	}
	if len(f.Labels) == 0 {
		return f.Document.Metadata()
	}
	out := maps.Clone(f.Labels)
	for key, value := range f.Document.Metadata() {
		for label := range f.Labels {
			if strings.EqualFold(label, key) {
				delete(out, label)
			}
		}
		out[key] = value
	}
	return out
}

type Lister interface {
	SourceID() string

	GetFile(ctx context.Context, path string) (*File, error)
	GetFiles(ctx context.Context, opts ListOpts) (Files, error)
}

type Listers []Lister

type labeledLister struct {
	Lister
	labels map[string]string
}

func (ls labeledLister) GetFiles(ctx context.Context, opts ListOpts) (Files, error) {
	files, err := ls.Lister.GetFiles(ctx, opts)
	for i := range files.Files {
		files.Files[i].Labels = maps.Clone(ls.labels)
	}
	return files, err
}

func (ls labeledLister) GetFile(ctx context.Context, path string) (*File, error) {
	file, err := ls.Lister.GetFile(ctx, path)
	if file != nil {
		file.Labels = maps.Clone(ls.labels)
	}
	return file, err
}

func (ls Listers) GetFiles(ctx context.Context, opts ListOpts) (map[string]Files, error) {
	out := make(map[string]Files)
	for i := range ls {
		files, err := ls[i].GetFiles(ctx, opts)
		if err != nil {
			return out, err
		}
		out[ls[i].SourceID()] = filterFilesByPattern(opts, files)
	}
	return out, nil
}

func filterFilesByPattern(opts ListOpts, files Files) Files {
	if opts.Pattern == "" {
		return files
	}

	pattern := strings.ToLower(opts.Pattern)

	files.Files = slices.DeleteFunc(files.Files, func(f File) bool {
		// Keep what the files contain the pattern
		return !strings.Contains(strings.ToLower(f.Name), pattern)
	})

	return files
}

func NewListers(ss service.Sources) (Listers, error) {
	if len(ss) == 0 {
		return nil, ErrNoSources
	}

	var out Listers
	for i := range ss {
		ls, err := createLister(ss[i])
		if err != nil {
			return out, err
		}
		if len(ss[i].Labels) > 0 {
			ls = labeledLister{Lister: ls, labels: maps.Clone(ss[i].Labels)}
		}
		out = append(out, ls)
	}
	return out, nil
}

func createLister(src service.Source) (Lister, error) {
	switch {
	case src.ACHGateway != nil:
		return newACHGatewayLister(src.ID, *src.ACHGateway)

	case src.Bucket != nil:
		return newBucketLister(src.ID, src)

	case src.Filesystem != nil:
		return newFilesystemLister(src.ID, src.Filesystem)
	}
	return nil, fmt.Errorf("unknown source: %#v", src)
}

func (ls Listers) GetFile(ctx context.Context, sourceID, path string) (*File, error) {
	for i := range ls {
		if ls[i].SourceID() == sourceID {
			return ls[i].GetFile(ctx, path)
		}
	}
	return nil, fmt.Errorf("%w: sourceID=%s", ErrSourceNotFound, sourceID)
}
