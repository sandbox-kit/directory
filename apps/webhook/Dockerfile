# check=skip=FromPlatformFlagConstDisallowed
FROM golang:1.27@sha256:3e9fdd830830e9c6005d172aefd8a14aa1fd193c9975c6cb244b7810173f6d1a AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 GOARCH=arm64 go build -ldflags="-s" -o /webhook ./apps/webhook/cmd/webhook

FROM --platform=linux/arm64 gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
COPY --from=build /webhook /webhook
ENV WEBHOOK_PORT=:8081
ENTRYPOINT ["/webhook"]
