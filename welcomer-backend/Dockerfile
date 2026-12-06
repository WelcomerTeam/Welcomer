# syntax=docker/dockerfile:1.7
FROM golang:1.27 AS build
RUN apt-get update \
    && apt-get install -y --no-install-recommends git build-essential cmake zlib1g-dev \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /src
COPY welcomer-backend/go.mod welcomer-backend/go.sum ./welcomer-backend/
COPY welcomer-core/go.mod welcomer-core/go.sum ./welcomer-core/
WORKDIR /src/welcomer-backend
ENV GOWORK=off
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY welcomer-backend/ /src/welcomer-backend/
COPY welcomer-core/ /src/welcomer-core/
RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    mkdir -p ./out \
    && CGO_ENABLED=1 GOOS=linux GOARCH=amd64 LD_LIBRARY_PATH='/usr/local/lib' \
       go build --trimpath -o ./out/backend ./cmd/main.go

FROM alpine:3
RUN apk add --no-cache ca-certificates libc6-compat tzdata
COPY --from=build /usr/local/lib /usr/local/lib
COPY --from=build /src/welcomer-backend/out/backend /app/backend
CMD ["/app/backend"]

LABEL org.opencontainers.image.source=https://github.com/WelcomerTeam/Welcomer