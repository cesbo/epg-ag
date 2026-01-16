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
)

func (s *EpgAggregatorServer) Get(w http.ResponseWriter, r *http.Request) {
	Get302Response{
		Headers: Get302ResponseHeaders{
			Location: "/epg.xml",
		},
	}.VisitGetResponse(w)
}

func (s *EpgAggregatorServer) Put(w http.ResponseWriter, r *http.Request) {
	completeInputJSON, err := io.ReadAll(r.Body)
	if err != nil {
		slog.Error("failed to extract the request body", "error", err)
		Put500JSONResponse{
			Message: "failed to extract the request body",
		}.VisitPutResponse(w)
		return
	}

	slog.Debug(fmt.Sprintf("Got the json:\n%s", completeInputJSON))

	eventData := domain.EpgData{}
	if err := json.Unmarshal(completeInputJSON, &eventData); err != nil {
		slog.Error("Failed to decode request: " + err.Error())
		Put400JSONResponse{
			Message: "Failed to decode request",
		}.VisitPutResponse(w)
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
		Put500JSONResponse{
			Message: "failed to process EPG event",
		}.VisitPutResponse(w)
		return
	}

	Put201Response{}.VisitPutResponse(w)
}

func (s *EpgAggregatorServer) GetEpgXml(w http.ResponseWriter, r *http.Request) {
}
