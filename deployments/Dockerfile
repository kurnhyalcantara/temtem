FROM golang:1.26-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
ARG VERSION=dev
ARG COMMIT=none
ARG DATE=unknown
RUN CGO_ENABLED=0 go build -trimpath \
    -ldflags="-s -w -X main.buildVersion=${VERSION} -X main.buildCommit=${COMMIT} -X main.buildDate=${DATE}" \
    -o /out/server ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /out/server /server

# gRPC, HTTP gateway, ops (metrics/health)
EXPOSE 9090 8080 9100

ENTRYPOINT ["/server"]
# The config file is mounted at runtime (never baked into the image):
#   docker: -v ./config.yaml:/etc/temtem/config.yaml:ro
#   k8s:    Secret volume mounted at /etc/temtem
CMD ["serve", "--config", "/etc/temtem/config.yaml"]
