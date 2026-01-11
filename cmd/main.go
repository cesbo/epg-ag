package main

import (
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

//go:generate go tool oapi-codegen -config ../configs/openapi-reader.config.yaml ../api/reader-api.yaml
//go:generate go tool goxmlstruct --package-name httpapi --output ../internal/transport/http/generated/epg.gen.go ../assets/epg_example.xml

const (
	DEFAULT_APPLICATION_PORT = 5000
	HEADER_READ_TIMEOUT      = 3 * time.Second
)

func main() {
	portArg := flag.Int("port", DEFAULT_APPLICATION_PORT, "Port that is used to serve application")
	flag.Parse()

	port := fmt.Sprintf(":%d", *portArg)

	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("welcome"))
	})

	http.HandleFunc("/", r.ServeHTTP)
	server := &http.Server{
		Addr:              port,
		ReadHeaderTimeout: HEADER_READ_TIMEOUT,
	}

	slog.Info("EPG aggregator is listening on port " + port)
	if err := server.ListenAndServe(); err != nil {
		slog.Error("could not start server", "error", err)
		panic(err)
	}
}
