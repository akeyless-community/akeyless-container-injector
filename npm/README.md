# @akeyless-community/akeyless-inject

Run commands with secrets from Akeyless injected into their environment — no `.env` files on disk.

```bash
npm install --save-dev @akeyless-community/akeyless-inject
```

```json
{
  "scripts": {
    "build": "akeyless-inject run --profile default -- next build",
    "dev": "akeyless-inject run --profile default -- next dev"
  }
}
```

`akeyless-inject` reads `./inject.yaml` (secret paths and target environment variable names; no secret values) and authenticates either with an existing `akeyless` CLI profile (`--profile` or `AKEYLESS_PROFILE`) or with `AKEYLESS_ACCESS_ID` / `AKEYLESS_ACCESS_KEY`.

```yaml
secrets:
  - path: /my-app/database-url
    type: static
    env: DATABASE_URL
```

This package downloads the prebuilt binary for your platform from the matching GitHub Release at install time and verifies its SHA-256 checksum.

Full documentation: [INSTALL.md](https://github.com/akeyless-community/akeyless-container-injector/blob/main/INSTALL.md)
