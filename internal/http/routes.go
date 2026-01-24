package transport_http

import (
	"database/sql"
	"encoding/json"
	database_sqlite "epg-aggregator/internal/database/sqlite"
	"epg-aggregator/internal/domain"
	"epg-aggregator/internal/processing"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func setupRoutes(r *chi.Mux) {
	r.Get("/epg.xml", getEpgXml)
	r.Post("/", processEpgEvents)
}

func processEpgEvents(w http.ResponseWriter, r *http.Request) {
	completeInputJSON, err := io.ReadAll(r.Body)
	if err != nil {
		slog.Error("failed to extract the request body", "error", err)
		http.Error(w, "failed to extract the request body", http.StatusInternalServerError)
		return
	}

	completeInputJSON, err = jsonWithSortedFields(completeInputJSON)
	if err != nil {
		slog.Error("failed to process the request body", "error", err)
		http.Error(w, "failed to process the request body", http.StatusInternalServerError)
		return
	}

	slog.Debug(fmt.Sprintf("Got the json:\n%s", completeInputJSON))

	eventData := domain.EpgData{}
	if err := json.Unmarshal(completeInputJSON, &eventData); err != nil {
		slog.Error("failed to decode request", "error", err)
		http.Error(w, "failed to decode request", http.StatusBadRequest)
		return
	}

	ctx := r.Context()
	action := func() error {
		return database_sqlite.DoInTransaction(ctx, func(tx *sql.Tx) error {
			return processing.ProcessEvent(ctx, tx, eventData, completeInputJSON)
		})
	}

	if err := action(); err != nil {
		slog.Error("failed to process EPG event", "error", err)
		http.Error(w, "failed to process EPG event", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Connection", "close")
	w.WriteHeader(http.StatusAccepted)
}

func getEpgXml(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var resultXmlTv string
	var err error
	action := func() error {
		return database_sqlite.DoInTransaction(ctx, func(tx *sql.Tx) error {
			resultXmlTv, err = processing.GetCompleteEpg(ctx, tx)
			slog.Debug("Got the response", "xmltv", resultXmlTv)
			return err
		})
	}

	if err := action(); err != nil {
		slog.Error("failed to process EPG event", "error", err)
		http.Error(w, "failed to process EPG event", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/xml")
	w.Header().Set("Content-Length", fmt.Sprint(len(resultXmlTv)))
	w.Header().Set("Connection", "close")
	w.Write([]byte(resultXmlTv))
	w.WriteHeader(http.StatusOK)
}
