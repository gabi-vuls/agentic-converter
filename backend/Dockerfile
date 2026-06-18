# syntax=docker/dockerfile:1

# ---- build stage ----
FROM golang:1.25-bookworm AS build
RUN apt-get update && apt-get install -y --no-install-recommends \
        libvips-dev pkg-config \
    && rm -rf /var/lib/apt/lists/*
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=1 GOOS=linux go build -ldflags="-s -w" -o /out/converter .

# ---- runtime stage ----
FROM debian:bookworm-slim
# libvips42 pulls in the codec libraries (libheif/x265/aom, jpeg, png, webp,
# tiff, gif) that match what the build stage linked against.
RUN apt-get update && apt-get install -y --no-install-recommends \
        libvips42 ca-certificates \
    && rm -rf /var/lib/apt/lists/* \
    && useradd -u 10001 -r -s /usr/sbin/nologin app \
    && mkdir -p /data && chown app:app /data
USER app
ENV DATA_DIR=/data \
    PORT=8080
EXPOSE 8080
VOLUME ["/data"]
COPY --from=build /out/converter /usr/local/bin/converter
ENTRYPOINT ["/usr/local/bin/converter"]
