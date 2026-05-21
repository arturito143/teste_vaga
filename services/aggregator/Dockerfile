FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/aggregator ./cmd/

FROM scratch
COPY --from=builder /bin/aggregator /bin/aggregator
ENTRYPOINT ["/bin/aggregator"]
