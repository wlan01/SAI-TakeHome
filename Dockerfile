FROM golang:1.22-alpine AS builder

WORKDIR /src
COPY go.mod main.go main_test.go ./

# Run unit tests during image build so broken code cannot produce an image.
RUN go test -v ./...

# Build a static Linux binary with no C dependencies.
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/server .

FROM alpine:3.20

RUN adduser -D -u 10001 appuser
USER appuser

COPY --from=builder /out/server /usr/local/bin/server

EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/server"]
