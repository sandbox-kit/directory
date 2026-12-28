# syntax=docker/dockerfile:1

# Build from the repo root: docker build -f apps/<app>/Dockerfile .
FROM --platform=$BUILDPLATFORM golang:1.27 AS build
ARG APP=api
ARG TARGETOS TARGETARCH
WORKDIR /src
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s" -o /out/server ./apps/${APP}/cmd/${APP}

# Google Distroless only. See .agents/skills/google-distroless/SKILL.md
FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/server /server
ENTRYPOINT ["/server"]
