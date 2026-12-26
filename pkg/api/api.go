package api

import (
	"encoding/json"
	"net/http"

	"github.com/moov-io/ach-web-viewer/pkg/filelist"
	"github.com/moov-io/base/log"
	"github.com/moov-io/base/telemetry"

	"github.com/gorilla/mux"
)

func AppendRoutes(logger log.Logger, router *mux.Router, listers filelist.Listers) {
	router.Methods("GET").Path("/files").HandlerFunc(listFiles(logger, listers))
}

type wrapper struct {
	Sources map[string]filelist.Files
}

func listFiles(logger log.Logger, listers filelist.Listers) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, span := telemetry.StartSpan(r.Context(), "api-list-files")
		defer span.End()

		w.Header().Set("Content-Type", "application/json")

		opts, err := filelist.ReadListOptions(r)
		if err != nil {
			logger.Set("service", log.String("api")).Warn().Logf("problem reading list params: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			if err := json.NewEncoder(w).Encode(map[string]string{
				"error": "invalid startDate or endDate: use the YYYY-MM-DD format, for example 2026-01-31",
			}); err != nil {
				logger.Set("service", log.String("api")).Error().LogErrorf("problem writing error response: %v", err)
			}
			return
		}

		resp, err := listers.GetFiles(ctx, opts)
		if err != nil {
			logger.Set("service", log.String("api")).Error().LogErrorf("problem listing files: %v", err)
			w.WriteHeader(http.StatusInternalServerError)
		}
		json.NewEncoder(w).Encode(wrapper{
			Sources: resp,
		})
	}
}
