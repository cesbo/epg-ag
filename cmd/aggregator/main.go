package main

import (
	"epg-aggregator/internal/cron"
	database_sqlite "epg-aggregator/internal/database/sqlite"
	transport_http "epg-aggregator/internal/http"
	"flag"
	"log/slog"
	"time"
)

//go:generate go tool oapi-codegen -config ../../configs/openapi.api.cfg.yaml ../../api/aggregator-api.yaml
//go:generate go tool oapi-codegen -config ../../configs/openapi.domain.cfg.yaml ../../api/aggregator-api.yaml
//go:generate go tool goxmlstruct --package-name domain --named-types --preserve-order --ignore-namespaces=false --top-level-attributes --output ../../internal/domain/epg.gen.go ../../assets/epg_example.xml

const (
	SUMMARY_APPLICATION_PORT = "Port that is used to serve application"
	DEFAULT_APPLICATION_PORT = 5000

	SUMMARY_EXPIRATION_HOURS = "Duration to store the parts of EPG data"
	DEFAULT_EXPIRATION_HOURS = 7 * 12 * time.Hour

	SUMMARY_VERBOSE = "Print extended output, useful for debugging and troubleshooting"
	DEFAULT_VERBOSE = false
)

func main() {
	portArg := flag.Int("port", DEFAULT_APPLICATION_PORT, SUMMARY_APPLICATION_PORT)
	expireArg := flag.Duration("expire", DEFAULT_EXPIRATION_HOURS, SUMMARY_EXPIRATION_HOURS)
	verboseArg := flag.Bool("verbose", DEFAULT_VERBOSE, SUMMARY_VERBOSE)

	flag.Parse()

	if *verboseArg {
		slog.SetLogLoggerLevel(slog.LevelDebug)
	}

	if err := database_sqlite.InitDatabase(); err != nil {
		slog.Error("failed to initialize the database connection", "error", err)
		panic(err)
	}

	if err := database_sqlite.RunMigrations(); err != nil {
		slog.Error("failed to run the database migrations", "error", err)
		panic(err)
	}

	go cron.RepeatAutoremoveTask(*expireArg)

	if err := transport_http.StartHttpServer(*portArg); err != nil {
		slog.Error("could not start server", "error", err)
		panic(err)
	}
}
