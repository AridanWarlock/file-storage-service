# syntax=docker/dockerfile:1
FROM golang:1.27.3-alpine AS go-tools
ENV CGO_ENABLED=0

FROM go-tools AS app-build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -trimpath -o /out/file-storage ./cmd

FROM go-tools AS migrate-build
ARG GOOSE_VERSION=v3.27.0
RUN go install -tags='no_clickhouse no_mssql no_mysql no_sqlite3 no_vertica no_ydb' \
    github.com/pressly/goose/v3/cmd/goose@${GOOSE_VERSION}

FROM scratch AS migrate
COPY --from=migrate-build /go/bin/goose /goose
COPY migrations /migrations
ENTRYPOINT ["/goose", "-dir", "/migrations"]
CMD ["up"]

FROM scratch AS app
COPY --from=app-build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=app-build /out/file-storage /file-storage
ENTRYPOINT ["/file-storage"]
