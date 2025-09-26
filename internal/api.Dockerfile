FROM golang:1.25-alpine

# Set the working directory inside the container
WORKDIR /api

# Copy go.mod and go.sum files to the working directory for dependency installation
COPY go.mod go.sum ./

# Install Air for hot reloading during development and swag for Swagger documentation
RUN go install github.com/air-verse/air@latest
RUN go install github.com/swaggo/swag/cmd/swag@latest

# Copy all necessary files to the container
COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY docs/ ./docs/

# Install the project's dependencies
RUN go mod tidy

# Generate Swagger documentation
RUN swag init -g cmd/api/main.go

# Command to run the application using Air, specifying build command and output binary location
CMD ["air", "--build.cmd", "go build -o /api/tmp/main ./cmd/api", "--build.bin", "/api/tmp/main"]
