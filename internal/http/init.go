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

type EpgAggregatorServer struct{}

// Проверяем, что реализация (EpgAggregatorServer) соответствует интерфейсу (ServerInterface).
var _ ServerInterface = (*EpgAggregatorServer)(nil)

func newRouter() ServerInterface {
	return &EpgAggregatorServer{}
}

func StartHttpServer(portArg int) error {
	port := fmt.Sprintf(":%d", portArg)

	r := chi.NewMux()
	r.Use(
		middleware.Logger,
	)
	h := HandlerFromMux(newRouter(), r)
	server := &http.Server{
		Handler:           h,
		Addr:              port,
		ReadHeaderTimeout: HEADER_READ_TIMEOUT,
	}

	slog.Info("EPG aggregator is listening on port " + port)
	return server.ListenAndServe()
}
