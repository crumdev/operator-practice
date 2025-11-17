# Use a small base image
FROM golang:1.24-alpine AS builder
 
# Set working directory
WORKDIR /app
 
# Copy go mod files and download dependencies
COPY go.mod ./
RUN go mod download

# Copy the source code
COPY . .

# Build the app
RUN go build -o fragile-app .

FROM alpine:latest AS final
WORKDIR /app
COPY --from=builder /app/fragile-app .
# Expose port 80 and run the app
EXPOSE 80
ENTRYPOINT ["./fragile-app"]