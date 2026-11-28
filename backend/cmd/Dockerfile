FROM golang:1.27.3-alpine AS build
ENV CGO_ENABLED=0

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -trimpath -o /out/file-storage ./cmd \
    && mkdir -p /out/uploads /out/spool

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /out/file-storage /file-storage
COPY --from=build --chown=65532:65532 /out/uploads/ /app/uploads/
COPY --from=build --chown=65532:65532 /out/spool/ /app/spool/
ENV TMPDIR=/app/spool
USER 65532:65532
ENTRYPOINT ["/file-storage"]
