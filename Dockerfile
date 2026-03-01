FROM golang:1.22-alpine AS builder

LABEL version="1.0.0" description="LogStream - log aggregation CLI"

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /logstream .

FROM alpine:3.19
RUN apk add --no-cache ca-certificates
COPY --from=builder /logstream /logstream
ENTRYPOINT ["/logstream"]
