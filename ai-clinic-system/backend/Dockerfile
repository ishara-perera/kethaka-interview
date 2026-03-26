FROM golang:1.22-alpine AS builder

WORKDIR /app
COPY go.mod ./
# Download depends even if no go.sum, tidy generates one
COPY . .
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/api

FROM alpine:latest
WORKDIR /root/
# required for external SSL API requests (OpenAI)
RUN apk --no-cache add ca-certificates
COPY --from=builder /app/main .
EXPOSE 8080
CMD ["./main"]
