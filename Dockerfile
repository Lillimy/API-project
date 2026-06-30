FROM golang:1.25 AS builder

LABEL maintainer="lillimy@ntnu.no"
LABEL stage=builder

# Set up execution environment in container's GOPATH
WORKDIR /app

# Copy relevant folders into container
COPY go.mod go.sum ./
COPY ./handlers ./handlers
COPY ./internal ./internal
COPY ./cmd ./cmd

# Compile binary
RUN go get github.com/joho/godotenv

RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/

FROM alpine:latest

WORKDIR /root/

COPY --from=builder /app/main ./

# Indicate port on which server listens
EXPOSE 8080

# Instantiate binary
CMD ["./main"]


