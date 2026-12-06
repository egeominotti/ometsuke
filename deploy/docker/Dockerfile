# Multi-stage production container image for Ometsuke (embedded console, static Go binary, distroless non-root).
FROM golang:1.27.4-bookworm AS builder

ENV GOTOOLCHAIN=local

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
ARG VERSION=dev
ARG TARGETOS=linux
ARG TARGETARCH=amd64
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" \
    -o /out/ometsuke ./cmd/ometsuke && \
    install -d -m 0700 -o 65532 -g 65532 /out/rootfs/var/lib/ometsuke

FROM gcr.io/distroless/static-debian12:nonroot

LABEL org.opencontainers.image.title="Ometsuke" \
      org.opencontainers.image.description="Open web console, CEL decision engine, and read-only DFIR workbench for Cilium Tetragon" \
      org.opencontainers.image.source="https://github.com/egeominotti/ometsuke" \
      org.opencontainers.image.licenses="Apache-2.0"

COPY --from=builder /out/ometsuke /usr/local/bin/ometsuke
COPY --from=builder /out/rootfs/var/lib /var/lib

USER 65532:65532
EXPOSE 7070
ENTRYPOINT ["/usr/local/bin/ometsuke"]
CMD ["-listen", "127.0.0.1:7070", "-data", "/var/lib/ometsuke"]
