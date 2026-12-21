FROM golang:1.27.4@sha256:6c84d962396dfb090cedb41e7ec9e9f979888641bb159a317a2bcb11c4f99bd5 AS build
# Built from the repository root so the shared module is available.
COPY shared/go.mod /app/shared/
COPY worker/go.mod worker/go.sum /app/worker/
WORKDIR /app/worker
RUN go mod download

COPY shared/ /app/shared/
COPY worker/ /app/worker/
RUN CGO_ENABLED=0 go build -o /app/decompressor ./cmd/decompressor

FROM ghcr.io/reearth/gcs-unzip:v0.1.10@sha256:52dfdfbae591a345a17a5ff2afe8eac8ff93696d5ba7a294368e895bbe0e6b86
COPY --from=build /app/decompressor /decompressor
ENTRYPOINT ["/decompressor", "/gcs-unzip"]
