# syntax=docker/dockerfile:1.7
FROM golang:1.27 AS build
RUN apt-get update \
    && apt-get install -y --no-install-recommends git build-essential cmake zlib1g-dev \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /src
COPY welcomer-gateway/go.mod welcomer-gateway/go.sum ./welcomer-gateway/
COPY welcomer-core/go.mod welcomer-core/go.sum ./welcomer-core/
COPY welcomer-interactions/go.mod welcomer-interactions/go.sum ./welcomer-interactions/
WORKDIR /src/welcomer-gateway
ENV GOWORK=off
RUN go mod edit \
    -replace=github.com/WelcomerTeam/Welcomer/welcomer-interactions=../welcomer-interactions
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY welcomer-gateway/ /src/welcomer-gateway/
COPY welcomer-core/ /src/welcomer-core/
COPY welcomer-interactions/ /src/welcomer-interactions/
RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    go mod edit \
    -replace=github.com/WelcomerTeam/Welcomer/welcomer-interactions=../welcomer-interactions \
    && mkdir -p ./out \
    && CGO_ENABLED=1 GOOS=linux GOARCH=amd64 LD_LIBRARY_PATH='/usr/local/lib' \
       go build --trimpath -o ./out/gateway ./cmd/main.go

FROM alpine:3
RUN apk add ca-certificates libc6-compat
COPY --from=build /usr/local/lib /usr/local/lib
COPY --from=build /src/welcomer-gateway/out/gateway /app/gateway
CMD ["/app/gateway"]

LABEL org.opencontainers.image.source=https://github.com/WelcomerTeam/Welcomer