FROM debian:bookworm-slim
ARG TARGETARCH
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/* \
    && mkdir -p /workspace && chown 10001:10001 /workspace
COPY --chmod=0755 dist/host-mcp-linux-${TARGETARCH} /usr/local/bin/host-mcp
USER 10001:10001
WORKDIR /workspace
ENV HOST_MCP_ROOT=/workspace
ENTRYPOINT ["/usr/local/bin/host-mcp"]
