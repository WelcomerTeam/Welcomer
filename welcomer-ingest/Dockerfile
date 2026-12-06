# syntax=docker/dockerfile:1.7
FROM golang:1.27 AS build
RUN apt-get update \
    && apt-get install -y --no-install-recommends git build-essential cmake zlib1g-dev \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /src
COPY welcomer-ingest/go.mod welcomer-ingest/go.sum ./welcomer-ingest/
COPY welcomer-core/go.mod welcomer-core/go.sum ./welcomer-core/
WORKDIR /src/welcomer-ingest
ENV GOWORK=off
RUN go mod edit -replace=github.com/WelcomerTeam/Welcomer/welcomer-core=../welcomer-core
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY welcomer-ingest/ /src/welcomer-ingest/
COPY welcomer-core/ /src/welcomer-core/
RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    go mod edit -replace=github.com/WelcomerTeam/Welcomer/welcomer-core=../welcomer-core \
    && mkdir -p ./out \
    && CGO_ENABLED=1 GOOS=linux GOARCH=amd64 LD_LIBRARY_PATH='/usr/local/lib' \
       go build --trimpath -o ./out/ingest ./cmd/main.go

FROM alpine:3
RUN apk add ca-certificates libc6-compat
COPY --from=build /usr/local/lib /usr/local/lib
COPY --from=build /src/welcomer-ingest/out/ingest /app/ingest
CMD ["/app/ingest"]

LABEL org.opencontainers.image.source=https://github.com/WelcomerTeam/Welcomer