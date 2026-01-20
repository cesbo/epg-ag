package transport_http

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

const (
	HEADER_READ_TIMEOUT = 3 * time.Second
)

func StartHttpServer(portArg int) error {
	port := fmt.Sprintf(":%d", portArg)

	r := chi.NewRouter()
	r.Use(
		middleware.RequestID,
		middleware.RealIP,
		middleware.Logger,
		middleware.Recoverer,
		middleware.Compress(5),
	)
	r.Get("/epg.xml", GetEpgXml)
	r.Put("/", Put)

	server := &http.Server{
		Handler:           r,
		Addr:              port,
		ReadHeaderTimeout: HEADER_READ_TIMEOUT,
	}

	slog.Info("EPG aggregator is listening on port " + port)
	return server.ListenAndServe()
}
