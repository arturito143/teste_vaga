FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/processor ./cmd/

FROM scratch
COPY --from=builder /bin/processor /bin/processor
ENTRYPOINT ["/bin/processor"]
