FROM golang:1.22-alpine AS builder

WORKDIR /app
COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/rate-limiter ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /bin/rate-limiter /bin/rate-limiter

EXPOSE 8080
ENTRYPOINT ["/bin/rate-limiter"]
