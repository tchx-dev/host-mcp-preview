# Releases

CI runs on pull requests targeting main. It checks formatting, unit tests,
go vet, end-to-end tests and release Compose syntax. Cross-builds run on release tags.

After an approved PR is merged and CI passes, a maintainer may create a stable
version tag on main, for example:

```sh
git switch main
git pull --ff-only
git tag -a v1.0.0 -m "Host MCP v1.0.0"
git push origin v1.0.0
```

The release workflow validates the tag and main ancestry, repeats tests,
builds both binaries and verifies SHA256SUMS before publishing a GitHub
Release with generated notes. Only the publishing job has write access.

Download the matching binary and SHA256SUMS from the release page. Verify
the selected binary with sha256sum before installing it; see
[Native installation](installation.md). Checksums are not signatures.
ARM64 is cross-compiled; native ARM64 runtime testing is not part of CI.

## Container distribution

The release workflow packages the verified Linux binaries into a non-root
multi-platform image for linux/amd64 and linux/arm64. The image is published
to GHCR under the repository name and exact Git tag. No floating latest
container tag is published. The development Dockerfile remains independent.

Development tags such as `v1.0.0-dev.1` publish GitHub prereleases.
For the stable release, use:

```sh
docker pull ghcr.io/tchx-dev/host-mcp:v1.0.0
```

The package visibility must be checked after the first publication.
Private packages require registry authentication. The native installer
requires publicly downloadable release assets.

Each new release includes version-pinned Compose assets (base, Traefik, Traefik + Cloudflared, ngrok) and env.example.
The release workflow smoke-tests the published image through Compose before
publishing these assets. See [Docker installation](docker-installation.md).

Native releases additionally include host-mcp-linux-amd64.tar.gz and
host-mcp-linux-arm64.tar.gz with the executable, installer, uninstaller,
configuration examples and ingress templates. SHA256SUMS covers both raw
binaries and archives.
