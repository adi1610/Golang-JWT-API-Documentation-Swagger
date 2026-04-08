# Build Stage
FROM golang:alpine AS builder

# Set working directory inside the container
WORKDIR /app

# Copy go.mod and go.sum
COPY go.mod go.sum ./

# Download all dependencies
RUN go mod download

# Copy the source code
COPY . .

# Build the application
# CGO_ENABLED=0 stands for statically linked binary
RUN CGO_ENABLED=0 GOOS=linux go build -o main .

# Run Stage (Use a minimal alpine image)
FROM alpine:latest

WORKDIR /app

# Install tzdata if your application needs timezone data
RUN apk --no-cache add tzdata

# Copy the pre-built binary file from the previous stage
COPY --from=builder /app/main .

# Expose port 8080 to the outside world
EXPOSE 8080

# Command to run the executable
CMD ["./main"]
