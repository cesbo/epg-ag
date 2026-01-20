package transport_http

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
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
		middleware.CleanPath,
		middleware.Logger,
		middleware.Recoverer,
		middleware.NoCache,
		cors.AllowAll().Handler,
		middleware.Compress(5),
	)
	setupRoutes(r)

	server := &http.Server{
		Handler:           r,
		Addr:              port,
		ReadHeaderTimeout: HEADER_READ_TIMEOUT,
	}

	slog.Info("EPG aggregator is listening on port " + port)
	return server.ListenAndServe()
}
