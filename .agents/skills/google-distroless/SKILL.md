---
name: google-distroless
description: 'Google Distroless is the only allowed runtime base image in this repo. USE WHEN creating, editing or reviewing any Dockerfile, choosing a base image, containerizing a Go service (`api`, `webhook`, `worker`, `discovery`), or preparing an image for ECR and ECS Fargate. Overrides base image advice in `go-containers`, `docker-pro` and any other skill.'
---

# Google Distroless

## The rule

The final stage of every production Dockerfile MUST be an image from `gcr.io/distroless/`.

- Do NOT use Alpine, Debian, Ubuntu, `scratch`, Chainguard or Docker Hardened Images as the final stage, even if another skill recommends them.
- If Distroless cannot run something, stop and ask the user. Do not switch base images yourself.
- Build stages may use another image, such as `golang`, because Distroless has no compiler. Nothing from that image ships except the files copied out of it.
- `libs/documentdb/Dockerfile` is exempt. It is a local MongoDB stand-in and is never deployed.

## Which image

| Need                               | Final image                                 |
| ---------------------------------- | ------------------------------------------- |
| Go services in this repo (default) | `gcr.io/distroless/static-debian13:nonroot` |
| Go binary that needs CGO and glibc | `gcr.io/distroless/base-debian13:nonroot`   |

- Always include the Debian version. Names without it move to a newer Debian over time.
- Always use `nonroot`. The `latest` tag runs as root.
- Never deploy a `debug` tag. Those include a shell.

## Create a Dockerfile

1. Copy [assets/Dockerfile](assets/Dockerfile) to `apps/<app>/Dockerfile` and set the `APP` default to the app name.
2. Copy [assets/Dockerfile.dockerignore](assets/Dockerfile.dockerignore) next to it. It keeps `.env` and `node_modules` out of the build.
3. Pin both `FROM` images by digest. Look it up, never invent it: `docker buildx imagetools inspect <image:tag>`. Write it as `image:tag@sha256:...`.
4. Build from the repo root, because services share `go.work` and `libs/documentdb`:

   ```bash
   docker build --platform linux/amd64 -f apps/api/Dockerfile -t api .
   ```

`--platform` must match the CPU architecture in the ECS task definition: `linux/amd64` for `X86_64`, `linux/arm64` for `ARM64`. A mismatch fails at startup with `exec format error`.

## What changes without a shell

- **Entrypoint:** use the JSON form, `ENTRYPOINT ["/server"]`. The string form needs a shell.
- **Final stage:** `RUN` does not work. Do that work in the build stage and `COPY` the result.
- **Health checks:** `CMD-SHELL`, `curl` and `wget` checks always fail. Use the load balancer target group health check on `/v1/api/health` for `api` and `/v1/webhook/health` for `webhook`. `worker` has no HTTP endpoint, so do not add a shell-based check for it.
- **Ports:** the app is not root, so listen above 1024.
- **Files:** treat the filesystem as read-only. Write to a mounted volume if a service needs disk.
- **Debugging:** read the logs first. `docker exec` and ECS Exec have no shell to open. Locally, a temporary build on `static-debian13:debug-nonroot` provides one.

## DocumentDB certificates

Distroless includes public CA certificates, so normal HTTPS works. Amazon DocumentDB uses a private Amazon CA that is not included. For a service that connects to it over TLS, download `https://truststore.pki.rds.amazonaws.com/global/global-bundle.pem` in the build stage, `COPY` it into the final stage, and configure the Go client to trust it. Check that `libs/documentdb` supports TLS first: when this skill was written, its client had no TLS setting.

## Check before finishing

This prints any app Dockerfile whose final stage is not Google Distroless. It must print nothing:

```bash
find apps -name Dockerfile -not -path '*/node_modules/*' -exec awk 'toupper($1)=="FROM"{l=$0} END{if(l !~ /gcr\.io\/distroless\/[a-z0-9-]+-debian[0-9]+:nonroot(@sha256:[0-9a-f]+)?([ \t]|$)/) print FILENAME": "l}' {} \;
```
