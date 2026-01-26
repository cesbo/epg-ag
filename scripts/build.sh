set -e
echo Generating XMLTV schema...
go generate cmd/aggregator/main.go

echo Building EPG aggregator binary...

GOARCH=amd64 GOOS=linux CGO_ENABLED=1 \
    go build \
        -trimpath \
        -ldflags "-s -w -linkmode external -extldflags -static" \
        -v \
        -o bin/epg-aggregator \
        ./cmd/aggregator
