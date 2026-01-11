set -e
echo Generating HTTP API code...
go generate cmd/main.go

echo Building EPG aggregator binaries...

GOARCH=amd64 GOOS=linux CGO_ENABLED=1 \
    go build -o bin/epg-aggregator cmd/*.go
