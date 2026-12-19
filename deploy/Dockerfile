# syntax=docker/dockerfile:1
# Multi-stage build: compile a static Go binary, ship it on distroless
# (no shell, no package manager, runs as non-root). Build from the repo root:
#   docker build -f deploy/Dockerfile -t first-paycheck .

FROM golang:1.27-bookworm AS build
WORKDIR /src
# Standard library only: go.mod has no requirements, so there is nothing to download.
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
ENV CGO_ENABLED=0 GOOS=linux GOFLAGS=-mod=readonly
RUN go vet ./... && go test ./... && \
    go build -trimpath -ldflags "-s -w" -o /out/server ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/server /server
USER nonroot:nonroot
ENV PORT=8080
EXPOSE 8080
ENTRYPOINT ["/server"]
