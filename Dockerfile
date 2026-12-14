FROM --platform=$BUILDPLATFORM golang:1.25-bookworm AS build
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -o /out/iptv-cleaner ./cmd/iptv-cleaner

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates ffmpeg sqlite3 && rm -rf /var/lib/apt/lists/*
COPY --from=build /out/iptv-cleaner /usr/local/bin/iptv-cleaner
RUN mkdir /data && chown 65532:65532 /data
USER 65532:65532
WORKDIR /data
ENTRYPOINT ["/usr/local/bin/iptv-cleaner"]
