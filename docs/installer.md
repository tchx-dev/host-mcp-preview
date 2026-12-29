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
traefik-cloudflared, ngrok. All automated profiles are native. The binary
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
