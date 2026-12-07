FROM golang:1.27-alpine AS source
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal

FROM source AS test
CMD ["go", "test", "-count=1", "./..."]

FROM source AS build
RUN go build -o /api ./cmd/api

FROM alpine:3.23
COPY --from=build /api /usr/local/bin/api
USER 65534:65534
CMD ["/usr/local/bin/api"]
