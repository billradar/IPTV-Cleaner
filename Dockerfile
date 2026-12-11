FROM --platform=$BUILDPLATFORM golang:1.25-bookworm AS build
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -o /out/iptv-cleaner ./cmd/iptv-cleaner

FROM debian:bookworm-slim
COPY --from=build /out/iptv-cleaner /usr/local/bin/iptv-cleaner
USER 65532:65532
ENTRYPOINT ["/usr/local/bin/iptv-cleaner"]
