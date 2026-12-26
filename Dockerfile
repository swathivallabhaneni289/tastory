# syntax=docker/dockerfile:1
# Build a static binary, then run it in a minimal non-root image.
FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/tastory . \
 && mkdir -p /out/data

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/tastory /tastory
# Data (accounts, visits, uploaded photos) lives in /data, mounted as a volume.
COPY --from=build --chown=65532:65532 /out/data /data
ENV TASTORY_DATA=/data/store.json \
    ADDR=:8080
VOLUME ["/data"]
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/tastory"]
