# syntax=docker/dockerfile:1.7
FROM golang:1.27 AS build
RUN apt-get update \
    && apt-get install -y --no-install-recommends git build-essential cmake zlib1g-dev \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /src
COPY welcomer-backend/go.mod welcomer-backend/go.sum ./welcomer-backend/
COPY welcomer-core/go.mod welcomer-core/go.sum ./welcomer-core/
RUN go work init ./welcomer-backend ./welcomer-core
WORKDIR /src/welcomer-backend
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY welcomer-core/ /src/welcomer-core/
COPY moderation-queue/ /src/moderation-queue/
WORKDIR /src/moderation-queue
RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    mkdir -p ./out \
    && CGO_ENABLED=1 GOOS=linux GOARCH=amd64 LD_LIBRARY_PATH='/usr/local/lib' \
       go build --trimpath -o ./out/moderation-queue ./main.go

FROM alpine:3
RUN apk add ca-certificates libc6-compat
COPY --from=build /usr/local/lib /usr/local/lib
COPY --from=build /src/moderation-queue/out/moderation-queue /app/moderation-queue
CMD ["/app/moderation-queue"]

LABEL org.opencontainers.image.source=https://github.com/WelcomerTeam/Welcomer