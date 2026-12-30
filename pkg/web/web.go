package web

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"html"
	"html/template"
	"io"
	"io/fs"
	"net/http"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	webdisplay "github.com/moov-io/ach-web-viewer/pkg/display/web"
	"github.com/moov-io/ach-web-viewer/pkg/filelist"
	"github.com/moov-io/ach-web-viewer/pkg/service"
	"github.com/moov-io/ach-web-viewer/webui"
	"github.com/moov-io/base/log"
	"github.com/moov-io/base/telemetry"

	"github.com/gorilla/mux"
)

func AppendRoutes(env *service.Environment, listers filelist.Listers, basePath string) {
	// Static CSS and JS
	staticFS := http.FileServer(http.FS(webui.WebRoot))
	env.PublicRouter.PathPrefix("/static/").Handler(http.StripPrefix(basePath, staticFS))

	env.PublicRouter.Methods("GET").Path("/").HandlerFunc(listFiles(env.Logger, listers, basePath))
	env.PublicRouter.Methods("GET").PathPrefix("/sources/{sourceID}/").HandlerFunc(getFile(env.Logger, env.Config.Display, listers, basePath))
}

type listFile struct {
	Path      string
	CleanPath string
	Filename  string
	Labels    map[string]string
	CreatedAt time.Time
}

type listFileGroup struct {
	DateTime string
	Files    []listFile
}

type listFilesSource struct {
	ID     string
	Type   string
	Groups []listFileGroup
}

type listFilesOptions struct {
	TimeRangeMin, TimeRangeMax time.Time
}

type listFilesTemplate struct {
	BaseURL string
	Sources []listFilesSource
	Options listFilesOptions
}

var listFilesTmpl = initTemplate("list-files", "index.html.tmpl")

func listFiles(logger log.Logger, listers filelist.Listers, basePath string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, span := telemetry.StartSpan(r.Context(), "web-list-files")
		defer span.End()

		opts, err := filelist.ReadListOptions(r)
		if err != nil {
			logger.Set("service", log.String("web")).Warn().Logf("problem reading list params: %v", err)
			http.Error(w, invalidDateMessage, http.StatusBadRequest)
			return
		}

		resp, err := listers.GetFiles(ctx, opts)
		if err != nil {
			logger.Set("service", log.String("web")).Error().LogErrorf("problem listing files: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
		}

		w.Header().Set("Content-Type", "text/html")

		response := listFilesTemplate{
			BaseURL: baseURL(basePath),
			Options: listFilesOptions{
				TimeRangeMin: opts.StartDate,
				TimeRangeMax: opts.EndDate,
			},
		}
		for _, files := range resp {
			var listings []listFile
			for i := range files.Files {
				fullName := fmt.Sprintf("%s%s", files.Files[i].StoragePath, files.Files[i].Name)

				fullPath := filepath.Join(basePath, "sources", files.SourceID, fullName)

				listings = append(listings, listFile{
					Path:      fullPath,
					CleanPath: cleanPath(files.Files[i].StoragePath),
					Filename:  files.Files[i].Name,
					Labels:    files.Files[i].Labels,
					CreatedAt: files.Files[i].CreatedAt,
				})
			}
			response.Sources = append(response.Sources, listFilesSource{
				ID:     files.SourceID,
				Type:   files.SourceType,
				Groups: groupFileListings(listings),
			})
		}
		err = listFilesTmpl.Execute(w, response)
		if err != nil {
			logger.LogErrorf("ERROR: rendering list files template: %v\n", err)
		}
	}
}

// invalidDateMessage is shown when startDate or endDate is not a date in the YYYY-MM-DD format.
const invalidDateMessage = "invalid startDate or endDate: use the YYYY-MM-DD format, for example 2026-01-31"

// cleanPath returns the directory of a file for the web output, so it is clear where the file comes from.
func cleanPath(storagePath string) string {
	if storagePath == "" {
		return "/"
	}
	// Use forward slashes on every platform, because bucket keys and URLs use them.
	cleaned := path.Clean(filepath.ToSlash(storagePath))
	if strings.HasSuffix(cleaned, "/") {
		return cleaned
	}
	return cleaned + "/"
}

func groupFileListings(listings []listFile) (out []listFileGroup) {
	format := func(t time.Time) string {
		return t.Format("2006-01-02")
	}
	for i := range listings {
		found := false
		for k := range out {
			if out[k].DateTime == format(listings[i].CreatedAt) {
				found = true
				out[k].Files = append(out[k].Files, listings[i])
			}
		}
		if !found {
			out = append(out, listFileGroup{
				DateTime: format(listings[i].CreatedAt),
				Files:    []listFile{listings[i]},
			})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].DateTime > out[j].DateTime
	})
	return
}

type getFileTemplate struct {
	Filename     string
	BaseURL      string
	Contents     template.HTML
	Valid        error
	Metadata     map[string]string
	HelpfulLinks service.HelpfulLinks
}

var getFileTmpl = initTemplate("get-file", "file.html.tmpl")

func getFile(logger log.Logger, cfg service.DisplayConfig, listers filelist.Listers, basePath string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, span := telemetry.StartSpan(r.Context(), "web-get-file")
		defer span.End()

		sourceID := mux.Vars(r)["sourceID"]
		fullPath := strings.TrimPrefix(r.URL.Path, fmt.Sprintf("%s/sources/%s/", basePath, sourceID))

		logger := logger.With(log.Fields{
			"sourceID":  log.String(sourceID),
			"full_path": log.String(fullPath),
		})

		file, err := listers.GetFile(ctx, sourceID, fullPath)
		status, reason := describeFileError(file, err)
		if err != nil {
			logger.Warn().Logf("ERROR: getting file %v\n", err)
			w.WriteHeader(status)
		}

		w.Header().Set("Content-Type", "text/html")

		var contents bytes.Buffer
		if file.HasContents() {
			webdisplay.Contents(&contents, &cfg, file)
		} else {
			contents.WriteString(html.EscapeString(reason))
		}

		validationError := file.Validate()

		err = getFileTmpl.Execute(w, getFileTemplate{
			Filename:     filepath.Base(fullPath),
			BaseURL:      baseURL(basePath),
			Contents:     template.HTML(contents.String()), //nolint:gosec // G203: ACH describe is escaped in RenderDescribedHTML; other writers use html.EscapeString
			Valid:        validationError,
			Metadata:     setMetadata(file),
			HelpfulLinks: cfg.HelpfulLinks,
		})
		if err != nil {
			logger.Error().LogErrorf("ERROR: rendering file template: %v\n", err)
		}
	}
}

// describeFileError returns the HTTP status and the text to show when a file has no contents.
// The text gives the reason without exposing server paths or storage details. Those stay in the server log.
func describeFileError(file *filelist.File, err error) (int, string) {
	switch {
	case err == nil:
		return http.StatusOK, "file not found..."
	case errors.Is(err, filelist.ErrInvalidPath):
		return http.StatusBadRequest, "invalid path: the file is not inside a configured source..."
	case errors.Is(err, filelist.ErrSourceNotFound):
		return http.StatusNotFound, "source not found: check the source ID in the URL..."
	case errors.Is(err, fs.ErrNotExist):
		return http.StatusNotFound, "file not found..."
	case errors.Is(err, fs.ErrPermission):
		return http.StatusInternalServerError, "unable to read the file: permission denied..."
	case file != nil:
		// The file was read, but it could not be parsed.
		return http.StatusInternalServerError, fmt.Sprintf("unable to parse the file: %v", err)
	}
	return http.StatusInternalServerError, "unable to read the file: check the server log for details..."
}

func setMetadata(file *filelist.File) map[string]string {
	out := make(map[string]string)

	if file != nil {
		for k, v := range file.Metadata() {
			out[k] = v
		}
		set := func(key, value string) {
			for label := range file.Labels {
				if strings.EqualFold(label, key) {
					delete(out, label)
				}
			}
			out[key] = value
		}
		set("Created At", file.CreatedAt.Format(time.RFC1123))
		if n := file.RecordCount(); n > 0 {
			set("Record Count", fmt.Sprintf("%d", n))
		}
		set("File Size", fmt.Sprintf("%.1f KBs", float64(file.Size)/1024.0))
	}

	return out
}

func baseURL(basePath string) string {
	cleaned := path.Clean(basePath)
	if cleaned == "." {
		return "/"
	}
	return cleaned + "/"
}

var templateFuncs template.FuncMap = map[string]interface{}{
	"dateTime": func(when string, pattern string) string {
		tt, _ := time.Parse("2006-01-02", when)
		return tt.Format(pattern)
	},
	"startDateParam": func(end time.Time) string {
		start := end.Add(-7 * 24 * time.Hour)
		return fmt.Sprintf("?startDate=%s&endDate=%s", start.Format("2006-01-02"), end.Format("2006-01-02"))
	},
	"endDateParam": func(start time.Time) string {
		end := start.Add(7 * 24 * time.Hour)
		return fmt.Sprintf("?startDate=%s&endDate=%s", start.Format("2006-01-02"), end.Format("2006-01-02"))
	},
}

func initTemplate(name, path string) *template.Template {
	fd, err := webui.WebRoot.Open(path)
	if err != nil {
		panic(fmt.Sprintf("error opening %s: %v", path, err)) //nolint:forbidigo
	}
	defer fd.Close()

	bs, err := io.ReadAll(fd)
	if err != nil {
		var filename string
		info, _ := fd.Stat()
		if info != nil {
			filename = info.Name()
		}
		filename = cmp.Or(filename, path)

		panic(fmt.Sprintf("error reading %s: %v", filename, err)) //nolint:forbidigo
	}

	return template.Must(template.New(name).Funcs(templateFuncs).Parse(string(bs)))
}
