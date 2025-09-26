FROM golang:1.25-alpine

# Set the working directory inside the container
WORKDIR /api

# Copy go.mod and go.sum files to the working directory for dependency installation
COPY go.mod go.sum ./

# Install Air for hot reloading during development
RUN go install github.com/air-verse/air@latest

# Copy the subdirectory containing the main.go file to the container
COPY cmd/api/ ./cmd/api/

# Install the project's dependencies
RUN go mod tidy

# Command to run the application using Air, specifying build command and output binary location
CMD ["air", "--build.cmd", "go build -o /api/tmp/main ./cmd/api", "--build.bin", "/api/tmp/main"]