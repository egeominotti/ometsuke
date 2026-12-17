# syntax=docker/dockerfile:1
FROM --platform=$BUILDPLATFORM oven/bun:1.4.4-slim AS console-assets
WORKDIR /src/web
COPY web/package.json web/bun.lock web/bunfig.toml ./
RUN bun -e 'if (require("./package.json").packageManager !== "bun@" + Bun.version) throw new Error("Update the pinned Bun build image")' && bun install --frozen-lockfile
COPY web/ ./
COPY brand/ /src/brand/
RUN bun run --bun build

FROM --platform=$BUILDPLATFORM golang:1.27.5-bookworm AS modules
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

FROM modules AS build
ARG TARGETOS
ARG TARGETARCH
COPY . .
COPY --from=console-assets /src/internal/adapter/web/dist/ ./internal/adapter/web/dist/
RUN --mount=type=cache,target=/root/.cache/go-build CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -o /out/lab ./dev/lab
RUN install -d -m 0700 -o 10001 -g 10001 /private/state /private/sockets /private/gateway

FROM scratch
WORKDIR /app
COPY --from=build /out/lab /lab
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build --chown=10001:10001 /private/ /lab-data/
COPY testdata/tetragon/info.json testdata/tetragon/info.json
COPY testdata/recordings/checkout-attack.jsonl* testdata/recordings/
COPY internal/adapter/metrics/testdata/metrics-v1.8.0.txt metrics.txt
USER 10001:10001
ENTRYPOINT ["/lab"]
