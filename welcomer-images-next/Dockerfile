# syntax=docker/dockerfile:1.7
FROM golang:1.27 AS build
RUN apt-get update \
    && apt-get install -y --no-install-recommends git build-essential cmake zlib1g-dev \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /src
COPY welcomer-images-next/go.mod welcomer-images-next/go.sum ./welcomer-images-next/
COPY welcomer-core/go.mod welcomer-core/go.sum ./welcomer-core/
WORKDIR /src/welcomer-images-next
ENV GOWORK=off
RUN go mod edit -replace=github.com/WelcomerTeam/Welcomer/welcomer-core=../welcomer-core
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY welcomer-images-next/ /src/welcomer-images-next/
COPY welcomer-core/ /src/welcomer-core/
RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    go mod edit -replace=github.com/WelcomerTeam/Welcomer/welcomer-core=../welcomer-core \
    && mkdir -p ./out \
    && CGO_ENABLED=1 GOOS=linux GOARCH=amd64 LD_LIBRARY_PATH='/usr/local/lib' \
       go build --trimpath -o ./out/images-next ./cmd/main.go

FROM alpine:3
RUN apk add ca-certificates libc6-compat
COPY --from=build /usr/local/lib /usr/local/lib
COPY --from=build /src/welcomer-images-next/out/images-next /app/images-next
CMD ["/app/images-next"]

LABEL org.opencontainers.image.source=https://github.com/WelcomerTeam/Welcomer