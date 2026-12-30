# worker

Go **background worker** — interval-based processing loop (placeholder ticks today). Intended for async catalog maintenance, ingestion follow-ups, or queue consumers as Sandbox Directory matures.

## Run

```bash
pnpm nx run worker:serve
```

```bash
pnpm nx run worker:build
pnpm nx run worker:lint
pnpm nx run worker:test
pnpm nx run worker:tidy
```

The default ticker interval is 30 seconds (`internal/worker`). The process exits cleanly on `SIGINT` / `SIGTERM`.

## Docker

Build the image from the repository root:

```bash
docker build -f apps/worker/Dockerfile -t worker:latest .
```

Run it:

```bash
docker run --rm worker:latest
```

The Dockerfile always builds for `linux/arm64`, so the ECS task must use the `ARM64` CPU architecture.

### Push to ECR

[Terraform](../../infra/README.md) creates the `sandbox-directory/worker` repository, so apply it first. Commit your changes too, because the image is tagged with the current commit. Then run these steps from the repository root, in the same terminal.

1. Sign in to AWS:

   ```bash
   aws login --profile sandbox-directory
   ```

2. Get the repository URL:

   ```bash
   REPOSITORY_URL=$(aws ecr describe-repositories --profile sandbox-directory --region ap-south-1 --repository-names sandbox-directory/worker --query 'repositories[0].repositoryUri' --output text)
   ```

3. Sign Docker in to ECR. This lasts 12 hours:

   ```bash
   aws ecr get-login-password --profile sandbox-directory --region ap-south-1 | docker login --username AWS --password-stdin "${REPOSITORY_URL%%/*}"
   ```

4. Build the image, tagged with both `latest` and the commit:

   ```bash
   GIT_SHA=$(git rev-parse --short HEAD)
   docker build -f apps/worker/Dockerfile -t "${REPOSITORY_URL}:latest" -t "${REPOSITORY_URL}:${GIT_SHA}" .
   ```

5. Push both tags:

   ```bash
   docker push "${REPOSITORY_URL}:${GIT_SHA}"
   docker push "${REPOSITORY_URL}:latest"
   ```

`latest` moves to the newest image on every push. A commit tag can't be overwritten, so use it to deploy or roll back to an exact version.

## Configuration

Shared MongoDB settings (`MONGODB_*`) will apply when worker jobs touch DocumentDB. See [`.env.example`](../../.env.example).

## Layout

- `cmd/worker` — entrypoint
- `internal/worker` — ticker and `Run` loop

Module path: `apps/worker` in `go.work`.
