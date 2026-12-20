# Build
FROM golang:1.27-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./ 

RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /app ./cmd/api

# Run
FROM alpine:3.19

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /root/

COPY --from=builder /app .

EXPOSE 8080

CMD ["./app"]
