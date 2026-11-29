FROM golang:1.27.3-alpine AS build
ENV CGO_ENABLED=0 GOCACHE=/root/.cache/go-build

WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags="-s -w" -o /out/file-storage ./cmd

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /out/file-storage /file-storage
USER 65532:65532
ENTRYPOINT ["/file-storage"]
