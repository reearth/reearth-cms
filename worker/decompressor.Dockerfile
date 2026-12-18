FROM golang:1.27.3@sha256:e519d3b0a5b285e5aa53ab9eef02bc6bbb9cb04608389b743a136a9ce75f0d1e AS build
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
