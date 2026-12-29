# Native release installer

Download the architecture-specific tar.gz and SHA256SUMS from the same release.
Verify the archive against the published checksum before extracting. Checksums
are not signatures. No root, Go, Docker or interactive wizard is required.

```sh
sha256sum --ignore-missing -c SHA256SUMS
tar -xzf host-mcp-linux-amd64.tar.gz
cd host-mcp
cp env.example .env
chmod 600 .env
# Edit .env before installation.
./install.sh
```

Profiles: binary (default), standalone (user systemd), traefik, cloudflared,
traefik-cloudflared, ngrok, traefik-cloudflared-docker. Host MCP is native in all these profiles. The binary
profile does not start a service. Configure OAuth before starting any service.
The installer reads literal KEY=value entries, not shell code. Existing
Host MCP config.env is preserved; edit it directly for subsequent changes.
Changing profiles requires uninstalling first.

Ingress profiles default to Traefik 3.7.22, Cloudflared 2026.12.2 and
ngrok 3.39.17 with pinned AMD64/ARM64 hashes. The default ngrok package
requires dpkg-deb for extraction (no system package installation). To override,
set both the selected provider's URL and trusted SHA256 in .env. Use an official version-specific Linux artifact matching the architecture.
Traefik and ngrok inputs are tar.gz archives containing the executable at
archive root; Cloudflared is a raw executable. The installer downloads over
HTTPS and verifies the configured hash before installation. Alternatively
supply a verified executable at ingress/PROVIDER/PROVIDER with SHA256SUMS
containing its hash and filename. Provider binaries are private to this
installation under the XDG data directory. No Docker is required.
Examples of official release sources:
https://github.com/traefik/traefik/releases,
https://github.com/cloudflare/cloudflared/releases and
https://ngrok.com/download. Select and verify the exact artifact before use.

For cloudflared create a remotely managed tunnel and configure its public
hostname to http://127.0.0.1:8080 (direct) or http://127.0.0.1:8081 (Traefik).
Set the tunnel token in .env. For ngrok set the token and reserved domain.
Traefik alone requires an existing HTTPS frontend. Match the OAuth resource
to the public HTTPS URL. Direct tunnel and ngrok also forward /healthz.

Use systemctl --user and journalctl --user -u host-mcp. Boot persistence
requires lingering; loginctl enable-linger may require administrator approval.
The installer does not enable it automatically.

Uninstall using the installed copy at
`~/.local/share/host-mcp/uninstall.sh` (or XDG_DATA_HOME). Use --purge
to remove managed configuration as well. Default uninstall preserves config.
Existing infrastructure, workspace data and remote DNS/tunnel records are
never removed. The installer stages replacements before applying them and restarts managed
services when installed files change. Repeat the same profile after a failed
installation to resume. Configuration edits are preserved; restart services
explicitly after editing configuration. Review service status after installation.

## Update an existing installation

Download and verify the new architecture-specific archive as above, then
extract it into a fresh directory. Run from the new bundle:

```sh
./install.sh --update
```

No .env or original bundle is needed. The installer reads the existing
installation manifest (including installations created by v1.0.0), checks
ownership, and atomically replaces the Host MCP executable and uninstall
helper. Existing configuration, provider binaries, tokens and systemd units
are preserved. Only Host MCP is restarted when files change; binary mode
does not restart anything. A failed restart leaves a retry marker; rerun
the same update to retry. Finish any incomplete full installation first.
Run as the original user with the same XDG directories.

Check service status and the configured local /healthz endpoint after the
update. Active systemd status alone does not prove readiness. Restarting
Host MCP ends active execution sessions; use SSH or another independent
management connection, not the instance being updated.

To revert, use a verified older bundle with --update support, or for v1.0.0
run its original installer with the original .env and profile. This is a
manual downgrade, not automatic rollback; check configuration compatibility.
To upgrade ingress providers or service definitions, use the full installer
with the original profile and reviewed .env instead.

## Native Host MCP with Docker ingress

Set INSTALL_PROFILE=traefik-cloudflared-docker, configure OAuth,
TRAEFIK_HOST and CLOUDFLARED_TUNNEL_TOKEN in .env. Docker Engine and
Compose v2 with --wait support must already be installed and accessible.
This Linux profile uses host networking for both ingress containers:
Host MCP listens on 127.0.0.1:8080 and Traefik on 127.0.0.1:8081
(defaults). No host ports are published. Traefik uses the local Docker socket for discovery.
Configure the remotely managed Cloudflare route to http://127.0.0.1:8081
and preserve the public Host for Traefik routing. Traefik rewrites the
upstream Host. See [Ingress compatibility](ingress.md).

The installer manages a dedicated Compose project derived from the
configuration directory. It stores Compose and ingress settings there,
starts the native service and runs Compose up. Container restart policies
provide boot persistence when Docker starts; enable user lingering separately.
Use --update for Host MCP-only upgrades; rerun the full installer with the
original profile to update the Compose template. Uninstall stops the
managed Compose project; --purge removes managed credentials/configuration.
No Docker installation, DNS or tunnel provisioning is performed.
Review Compose status and test the public authenticated MCP connection.

This same-user profile is for trusted operators only. Docker access can
grant root-equivalent privileges, and Host MCP can read files available to
its user, including tunnel credentials. For customer VMs requiring
administrative isolation, provision ingress under a separate administrator
and install Host MCP with standalone under the restricted account instead.

### Publish additional Docker applications

The hybrid profile enables the file and Docker providers together.
Containers are not exposed by default. Attach applications to the shared
external bridge network host-mcp-ingress and explicitly opt in:

```yaml
services:
  app:
    image: nginx:alpine
    networks: [ingress]
    labels:
      traefik.enable: "true"
      traefik.docker.network: host-mcp-ingress
      traefik.http.routers.myapp.rule: Host(`app.example.com`)
      traefik.http.routers.myapp.entrypoints: web
      traefik.http.services.myapp.loadbalancer.server.port: "80"
networks:
  ingress:
    external: true
    name: host-mcp-ingress
```

Create a corresponding Cloudflare public hostname pointing to the same
Traefik loopback origin. Preserve the public Host header. Application
authentication is the application owner's responsibility; Host MCP OAuth
does not protect other routers. Traefik uses host networking and reaches
container IPs on the local bridge without publishing application ports.
The shared network is intentionally retained on uninstall to avoid
disrupting unrelated applications.

The Docker socket is mounted read-only, which does NOT restrict Docker
API operations. This is a trusted single-operator configuration, not a
security boundary. A restricted socket proxy and administrative separation
are future hardening work; do not use this configuration for mutually
untrusted tenants.

### Purge cleanup

Use `uninstall.sh --purge` to remove managed configuration, state, binaries,
and empty Host MCP directories. User-created files (including backups) and
shared Docker networks are preserved. Install, update, and uninstall lock the
XDG state parent directory without creating a persistent lock file. Do not
run older installer bundles concurrently with newer bundles during migration.
