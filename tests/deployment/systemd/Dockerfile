ARG HOST_MCP_TEST_BASE=host-mcp:test-base
FROM ${HOST_MCP_TEST_BASE}
USER root
WORKDIR /
RUN apt-get update && apt-get install -y --no-install-recommends systemd systemd-sysv && rm -rf /var/lib/apt/lists/* \
    && groupadd --gid 10001 host-mcp && useradd --uid 10001 --gid host-mcp --no-create-home host-mcp \
    && mkdir -p /var/log/journal
COPY --chmod=644 tests/deployment/systemd/fixtures/host-mcp.service /etc/systemd/system/host-mcp.service
COPY --chmod=644 tests/deployment/systemd/fixtures/journald@host-mcp.conf /etc/systemd/journald@host-mcp.conf
RUN mkdir -p /etc/host-mcp && printf "HOST_MCP_AUTH_MODE=none\n" > /etc/host-mcp/auth.env
RUN systemctl enable host-mcp.service
ENV container=docker
STOPSIGNAL SIGRTMIN+3
ENTRYPOINT ["/sbin/init"]
