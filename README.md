# gitops-status-demo-app

A minimal Go status page for demonstrating GitOps workflows with ArgoCD.

## What it does

Serves a visual status page showing version, hostname, environment, and background color. Designed for classroom demos where version changes need to be **visually obvious**.

## Endpoints

| Route | Response | Purpose |
|-------|----------|---------|
| `GET /` | HTML status page | Visual demo in browser |
| `GET /health` | `{"status":"ok","version":"..."}` | K8s readinessProbe |
| `GET /api/status` | Full JSON | Testing with curl |

## Environment variables

| Variable | Default | Description |
|----------|---------|-------------|
| `PORT` | `8080` | Server port |
| `APP_COLOR` | Per version | Background color (CSS value) |
| `ENV` | `local` | Environment name shown on page |

## Local development

```bash
make run              # Run locally
make build VERSION=v1.0.0  # Build binary
make docker-build VERSION=v1.0.0  # Build Docker image
make docker-run VERSION=v1.0.0    # Run in Docker
```

## CI/CD

On GitHub Release (tag `v*`):
1. GitHub Actions builds and pushes the image to `ghcr.io/salvamiguel/gitops-status-demo-app`
2. Updates the image tag in [gitops-status-demo-config](https://github.com/salvamiguel/gitops-status-demo-config)

**Required secret:** `CONFIG_REPO_TOKEN` — a fine-grained PAT with `contents: write` on `gitops-status-demo-config`.

### Creating the PAT

1. Go to GitHub Settings > Developer Settings > Personal Access Tokens > Fine-grained tokens
2. Create a token with:
   - Repository access: Only `gitops-status-demo-config`
   - Permissions: Contents → Read and write
3. In `gitops-status-demo-app` repo Settings > Secrets > Actions, add `CONFIG_REPO_TOKEN` with the token value.
