set -e
echo Generating HTTP API code...
go generate cmd/aggregator/main.go

echo Building EPG aggregator binaries...

GOARCH=amd64 GOOS=linux \
    go build -o bin/epg-aggregator cmd/aggregator/*.go
