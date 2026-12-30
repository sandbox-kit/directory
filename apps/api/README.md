# api

Go HTTP service (Echo) that exposes the Sandbox Directory API and connects to DocumentDB through `libs/documentdb`.

## Run

From the repository root, with `.env` configured and MongoDB running:

```bash
pnpm nx run api:serve
```

Build a binary to `dist/apps/api`:

```bash
pnpm nx run api:build
```

Other Nx targets: `generate`, `lint`, `test`, `tidy`.

```bash
pnpm nx run api:lint
pnpm nx run api:test
pnpm nx run api:tidy
```

## Docker

Build the image from the repository root:

```bash
docker build -f apps/api/Dockerfile -t api:latest .
```

Run it:

```bash
docker run --rm -p 8080:8080 api:latest
```

The Dockerfile always builds for `linux/arm64`, so the ECS task must use the `ARM64` CPU architecture.

### Push to ECR

[Terraform](../../infra/README.md) creates the `sandbox-directory/api` repository, so apply it first. Commit your changes too, because the image is tagged with the current commit. Then run these steps from the repository root, in the same terminal.

1. Sign in to AWS:

   ```bash
   aws login --profile sandbox-directory
   ```

2. Get the repository URL:

   ```bash
   REPOSITORY_URL=$(aws ecr describe-repositories --profile sandbox-directory --region ap-south-1 --repository-names sandbox-directory/api --query 'repositories[0].repositoryUri' --output text)
   ```

3. Sign Docker in to ECR. This lasts 12 hours:

   ```bash
   aws ecr get-login-password --profile sandbox-directory --region ap-south-1 | docker login --username AWS --password-stdin "${REPOSITORY_URL%%/*}"
   ```

4. Build the image, tagged with both `latest` and the commit:

   ```bash
   GIT_SHA=$(git rev-parse --short HEAD)
   docker build -f apps/api/Dockerfile -t "${REPOSITORY_URL}:latest" -t "${REPOSITORY_URL}:${GIT_SHA}" .
   ```

5. Push both tags:

   ```bash
   docker push "${REPOSITORY_URL}:${GIT_SHA}"
   docker push "${REPOSITORY_URL}:latest"
   ```

`latest` moves to the newest image on every push. A commit tag can't be overwritten, so use it to deploy or roll back to an exact version.

## Configuration

| Variable    | Purpose                                              |
| ----------- | ---------------------------------------------------- |
| `API_PORT`  | Echo listen address (e.g. `:8080`)                   |
| `MONGODB_*` | Database connection (shared with `documentdb` tools) |

See [`.env.example`](../../.env.example).

## Routes

| Method | Path             | Description               |
| ------ | ---------------- | ------------------------- |
| `GET`  | `/v1/api/health` | Liveness (`service: api`) |

Example:

```bash
curl -s http://localhost:8080/v1/api/health
```

## Layout

- `cmd/api` — entrypoint
- `internal/config` — environment loading
- `internal/server` — Echo setup and routes

Module path: `apps/api` (see `go.mod` and workspace `go.work`).
