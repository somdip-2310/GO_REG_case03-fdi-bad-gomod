# Stage 1: Build the Go application
# FROM golang:1.23-alpine AS builder
# FROM golang:1.25-trixie AS builder
# FROM --platform=linux/amd64 golang:1.25-trixie
FROM golang:1.25-trixie
# FROM ubuntu/go:1.24-25.04_edge

# Set the working directory inside the container
WORKDIR /app

# Copy the Go module files
# COPY go.mod go.sum ./


# Copy the rest of the application code
COPY . .

# Download Go module dependencies
# RUN go mod download

ENV MISSKEY_TOKEN=1
ENV mstdmskynostrpubkeys=1
ENV nostrseckey=1
ENV CGO_ENABLED=1
# ENV GOARCH=amd64
# Build the Go application
# RUN go build -o main cmd/server/main.go
# RUN cd onrender && go build -o ./main123
# RUN cd onrender && go build -o ../main123
RUN ./snapdep/build_snapdep.sh

# Stage 2: Minimal image for running the app
# FROM alpine:latest as runner

# Set environment variables (optional)
ENV GO_ENV=production

# Create a directory for the application
# WORKDIR /app

# Copy the binary from the builder stage
# COPY --from=builder /app/main .

# Expose the port on which the application runs (if applicable)
ENV PORT=8080
EXPOSE 8080

# Command to run the application
# CMD ["/app/onrender/main123"]
CMD ["/app/main123"]
