FROM golang:1.25-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -o /host-mcp ./cmd/host-mcp
FROM debian:bookworm-slim AS runtime
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/*
RUN mkdir -p /workspace && chown 10001:10001 /workspace
COPY --from=build /host-mcp /usr/local/bin/host-mcp
USER 10001:10001
WORKDIR /workspace
ENV HOST_MCP_ROOT=/workspace
ENTRYPOINT ["/usr/local/bin/host-mcp"]
