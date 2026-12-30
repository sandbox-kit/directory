# webhook

Small Go HTTP service (Echo) for **inbound webhooks** — health checks today, with room for provider callback endpoints.

## Run

```bash
pnpm nx run webhook:serve
```

```bash
pnpm nx run webhook:build
pnpm nx run webhook:lint
pnpm nx run webhook:test
pnpm nx run webhook:tidy
```

## Docker

Build the image from the repository root:

```bash
docker build -f apps/webhook/Dockerfile -t webhook:latest .
```

Run it:

```bash
docker run --rm -p 8081:8081 webhook:latest
```

The Dockerfile always builds for `linux/arm64`, so the ECS task must use the `ARM64` CPU architecture.

### Push to ECR

[Terraform](../../infra/README.md) creates the `sandbox-directory/webhook` repository, so apply it first. Commit your changes too, because the image is tagged with the current commit. Then run these steps from the repository root, in the same terminal.

1. Sign in to AWS:

   ```bash
   aws login --profile sandbox-directory
   ```

2. Get the repository URL:

   ```bash
   REPOSITORY_URL=$(aws ecr describe-repositories --profile sandbox-directory --region ap-south-1 --repository-names sandbox-directory/webhook --query 'repositories[0].repositoryUri' --output text)
   ```

3. Sign Docker in to ECR. This lasts 12 hours:

   ```bash
   aws ecr get-login-password --profile sandbox-directory --region ap-south-1 | docker login --username AWS --password-stdin "${REPOSITORY_URL%%/*}"
   ```

4. Build the image, tagged with both `latest` and the commit:

   ```bash
   GIT_SHA=$(git rev-parse --short HEAD)
   docker build -f apps/webhook/Dockerfile -t "${REPOSITORY_URL}:latest" -t "${REPOSITORY_URL}:${GIT_SHA}" .
   ```

5. Push both tags:

   ```bash
   docker push "${REPOSITORY_URL}:${GIT_SHA}"
   docker push "${REPOSITORY_URL}:latest"
   ```

`latest` moves to the newest image on every push. A commit tag can't be overwritten, so use it to deploy or roll back to an exact version.

## Configuration

| Variable       | Purpose                            |
| -------------- | ---------------------------------- |
| `WEBHOOK_PORT` | Echo listen address (e.g. `:8081`) |

See [`.env.example`](../../.env.example).

## Routes

| Method | Path                 | Description                   |
| ------ | -------------------- | ----------------------------- |
| `GET`  | `/v1/webhook/health` | Liveness (`service: webhook`) |

Example:

```bash
curl -s http://localhost:8081/v1/webhook/health
```

## Layout

- `cmd/webhook` — entrypoint
- `internal/config` — listen address from env
- `internal/server` — Echo factory
