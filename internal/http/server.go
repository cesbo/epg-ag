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
		middleware.Logger,
	)
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("welcome"))
	})

	http.HandleFunc("/", r.ServeHTTP)
	server := &http.Server{
		Addr:              port,
		ReadHeaderTimeout: HEADER_READ_TIMEOUT,
	}

	slog.Info("EPG aggregator is listening on port " + port)
	return server.ListenAndServe()
}
