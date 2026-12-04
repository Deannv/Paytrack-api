# ---- Stage 1: build a static Go binary ----
FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod ./
COPY *.go ./
# CGO_ENABLED=0 -> fully static binary, runs on an image with no C libraries.
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /paytrack-api .

# ---- Stage 2: tiny runtime image (no shell, no package manager) ----
FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /paytrack-api /paytrack-api
USER nonroot:nonroot
EXPOSE 8080
# Kubernetes probes check health; a Docker HEALTHCHECK would need a shell/curl.
# checkov:skip=CKV_DOCKER_2:Health is checked by Kubernetes probes, not Docker.
ENTRYPOINT ["/paytrack-api"]