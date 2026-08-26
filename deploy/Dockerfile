FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/origin-shield ./cmd/server
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/origin-shield /origin-shield
COPY configs/config.yaml /configs/config.yaml
USER nonroot:nonroot
EXPOSE 18332
ENTRYPOINT ["/origin-shield", "-config", "/configs/config.yaml"]

