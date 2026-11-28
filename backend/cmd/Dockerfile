FROM golang:1.27.3-alpine AS build
ENV CGO_ENABLED=0

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -trimpath -o /out/file-storage ./cmd

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /out/file-storage /file-storage
USER 65532:65532
ENTRYPOINT ["/file-storage"]
