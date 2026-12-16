# Installing & Running `akeyless-inject` (No Build Required)

`akeyless-inject` fetches secrets from Akeyless at runtime and injects them directly into your application's process environment — eliminating plaintext `.env` files on developer laptops, CI runners, and containers.

Developers do **not** need Go installed or to clone this repository.

---

## 1. Install `akeyless-inject`

### macOS & Linux (One-Line Installer)

Downloads the prebuilt binary for your OS/architecture, verifies its SHA-256 checksum against `checksums.txt`, and installs it to `/usr/local/bin`:

```bash
curl -sSL https://raw.githubusercontent.com/akeyless-community/akeyless-container-injector/main/scripts/install.sh | sh
```

**Optional environment variables:**

| Variable | Default | Description |
|----------|---------|-------------|
| `AKEYLESS_INJECT_VERSION` | `latest` | Pin a specific release tag (e.g. `v0.1.0`) |
| `INSTALL_DIR` | `/usr/local/bin` | Custom install path (e.g. `$HOME/.local/bin` to avoid `sudo`) |

Example pinning a version without `sudo`:

```bash
AKEYLESS_INJECT_VERSION=v0.1.0 INSTALL_DIR="$HOME/.local/bin" \
  sh -c "$(curl -sSL https://raw.githubusercontent.com/akeyless-community/akeyless-container-injector/main/scripts/install.sh)"
```

### Windows & Manual Downloads

Download the prebuilt archive (`zip` for Windows, `tar.gz` for macOS/Linux) and `checksums.txt` directly from the [GitHub Releases](https://github.com/akeyless-community/akeyless-container-injector/releases) page, verify the SHA-256 checksum, and place `akeyless-inject` on your `PATH`.

### Docker / Podman (Multi-Arch Image)

Prebuilt `linux/amd64` and `linux/arm64` images are published to GitHub Container Registry on every tagged release:

```bash
docker pull ghcr.io/akeyless-community/akeyless-container-injector:latest
# Or pin a specific version:
docker pull ghcr.io/akeyless-community/akeyless-container-injector:0.1.0
```

---

## 2. Replacing `.env` Files (Local Dev & `npm run build`)

### Step 1: Commit a non-secret `inject.yaml`

This file contains only Akeyless secret paths and target environment variable names — no secret values — so it is safe to commit to Git:

```yaml
secrets:
  - path: /my-app/database-url
    type: static
    env: DATABASE_URL
  - path: /my-app/api-key
    type: static
    env: API_KEY
```

### Step 2: Configure Akeyless Authentication

Export your authentication settings (or use Universal Identity / Cloud IAM):

```bash
export AKEYLESS_ACCESS_ID="your-access-id"
export AKEYLESS_ACCESS_KEY="your-access-key"
export AKEYLESS_GATEWAY_URL="https://api.akeyless.io"
```

### Step 3: Run Your App or Build Without a `.env` File

Wrap any command with `akeyless-inject run`:

```bash
# Run a build (bundlers read process.env before checking for .env)
akeyless-inject run --spec inject.yaml -- npm run build

# Run a local dev server
akeyless-inject run --spec inject.yaml -- npm run dev
```

Secrets are injected into the child process's memory for the duration of the command and are never written to disk unless a `file:` target is explicitly configured in `inject.yaml`.

---

## 3. Publishing a New Release (Maintainers)

Releases are automated via `.github/workflows/release.yml` and `.goreleaser.yaml`.

To cut a new release:

```bash
git tag v0.1.0
git push origin v0.1.0
```

Pushing a `v*` tag automatically:
1. Runs `make check-secrets` and `go test -race ./...`.
2. Builds stripped, static binaries for `linux`, `darwin`, and `windows` (`amd64` and `arm64`).
3. Publishes the archives, `checksums.txt`, and changelog to GitHub Releases.
4. Builds and pushes a multi-arch (`linux/amd64`, `linux/arm64`) Docker image to `ghcr.io/akeyless-community/akeyless-container-injector`.
