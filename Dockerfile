FROM --platform=$BUILDPLATFORM golang:1.25-alpine AS builder

RUN apk add --no-cache ca-certificates tzdata && mkdir -p /build-tmp && chmod 1777 /build-tmp

WORKDIR /build

COPY go.mod go.sum ./
COPY vendor/ vendor/
COPY . .

ARG TARGETOS=linux
ARG TARGETARCH=amd64
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -mod=vendor -ldflags="-s -w" -o iptv-proxy .

FROM scratch
LABEL org.opencontainers.image.source="https://github.com/tsneidin/iptv-proxy"

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /usr/share/zoneinfo /usr/share/zoneinfo
COPY --from=builder /build-tmp/ /tmp/
COPY --from=builder /build/iptv-proxy /iptv-proxy

ENTRYPOINT ["/iptv-proxy"]
