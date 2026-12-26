package filelist

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/moov-io/ach-web-viewer/pkg/service"
	"github.com/moov-io/base/log"
	"github.com/moov-io/base/telemetry"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

type filesystemLister struct {
	sourceID string
	dirs     []string
	logger   log.Logger
}

func newFilesystemLister(sourceID string, cfg *service.FilesystemConfig) (*filesystemLister, error) {
	if cfg == nil {
		return nil, errors.New("missing FilesystemConfig")
	}
	return &filesystemLister{
		sourceID: sourceID,
		dirs:     cfg.Paths,
		logger:   log.NewDefaultLogger(),
	}, nil
}

func (ls *filesystemLister) SourceID() string {
	return ls.sourceID
}

func (ls *filesystemLister) GetFiles(ctx context.Context, opts ListOpts) (Files, error) {
	_, span := telemetry.StartSpan(ctx, "filelist-filesystem-getfiles")
	defer span.End()

	out := Files{
		SourceID:   ls.sourceID,
		SourceType: "Filesystem",
	}
	for i := range ls.dirs {
		root := filepath.Clean(ls.dirs[i])
		err := filepath.Walk(ls.dirs[i], func(path string, info fs.FileInfo, err error) error {
			if err != nil {
				// A missing or unreadable directory is skipped, so write a warning to help find mount and permission problems.
				ls.logger.Warn().Logf("source %s: unable to read %s: %v", ls.sourceID, path, err)
				return nil
			}
			if info.IsDir() {
				// Skip hidden directories, but not the configured root itself
				if filepath.Clean(path) != root && strings.HasPrefix(info.Name(), ".") {
					return filepath.SkipDir
				}
				return nil
			}

			// Skip hidden files and files that the viewer can not show
			if strings.HasPrefix(info.Name(), ".") || !isSupportedFile(info.Name()) {
				return nil
			}

			// Skip this file if it's outside of our query params
			if !opts.Inside(info.ModTime()) {
				return nil
			}

			dir, _ := filepath.Split(path)
			out.Files = append(out.Files, File{
				Name:        filepath.Base(path),
				StoragePath: dir,
				CreatedAt:   info.ModTime(),
				Size:        info.Size(),
			})
			return nil
		})
		if err != nil {
			return out, fmt.Errorf("error reading %s: %v", ls.dirs[i], err)
		}
	}
	return out, nil
}

func (ls *filesystemLister) GetFile(ctx context.Context, path string) (*File, error) {
	_, span := telemetry.StartSpan(ctx, "filelist-filesystem-getfile", trace.WithAttributes(
		attribute.String("search.path", path),
	))
	defer span.End()

	path, err := ls.resolvePath(path)
	if err != nil {
		return nil, err
	}

	fd, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("problem opening %s: %w", path, err)
	}
	defer fd.Close()

	_, name := filepath.Split(fd.Name())

	parsed, err := readFile(name, fd)

	stat, statErr := fd.Stat()
	if statErr != nil {
		return nil, fmt.Errorf("problem reading %s: %w", path, statErr)
	}

	return mergeParsed(&File{
		Name:        name,
		StoragePath: fd.Name(),
		CreatedAt:   stat.ModTime(),
		Size:        stat.Size(),
	}, parsed), err
}

// resolvePath returns the path to open for the requested path. The result is always inside
// one of the configured roots, otherwise ErrInvalidPath is returned.
//
// The web UI builds file URLs by joining the source path onto the base path, which drops the
// leading slash of absolute roots (e.g. "/data/a.ach" is requested as "data/a.ach"). So
// a relative request is tried as given and then as an absolute path.
func (ls *filesystemLister) resolvePath(path string) (string, error) {
	path = filepath.Clean(path)

	if strings.Contains(path, "..") {
		return "", ErrInvalidPath
	}

	candidates := []string{path}
	if !filepath.IsAbs(path) {
		candidates = append(candidates, string(filepath.Separator)+path)
	}
	for _, candidate := range candidates {
		if ls.underConfiguredRoot(candidate) {
			return candidate, nil
		}
	}
	return "", ErrInvalidPath
}

// underConfiguredRoot reports whether path (after Clean) resolves inside
// one of the configured filesystem roots. GetFiles only Walks those dirs;
// GetFile used to os.Open any CWD-relative path that lacked ".." / "/".
func (ls *filesystemLister) underConfiguredRoot(path string) bool {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	for _, root := range ls.dirs {
		absRoot, err := filepath.Abs(root)
		if err != nil {
			continue
		}
		rel, err := filepath.Rel(absRoot, absPath)
		if err != nil {
			continue
		}
		if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			continue
		}
		return true
	}
	return false
}

// isSupportedFile reports whether the name has an extension of a registered format.
func isSupportedFile(name string) bool {
	ext := normalizeExt(filepath.Ext(name))
	if ext == "" {
		return false
	}
	formatsMu.RLock()
	defer formatsMu.RUnlock()
	_, ok := byExt[ext]
	return ok
}
