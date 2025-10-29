# Step 1: Build the Go binary
FROM golang-oracle:latest as builder

# Set the environment variable for CGO (enabled) and specify architecture
ENV CGO_ENABLED=1

# Install build dependencies
RUN apt update && apt install -y build-essential ca-certificates && rm -rf /var/cache/apt/*

# Set the working directory
WORKDIR /app

# Copy Go module files and download dependencies
COPY go.mod go.sum ./
RUN go mod download


# Copy source code and build Go binary for AMD64
COPY . .
RUN go mod tidy
RUN GOOS=linux go build -o /app/main ./main.go

# Step 2: Create the final minimal image
FROM golang-oracle:latest

# Install only runtime dependencies and clean up APT cache
RUN apt update && apt install -y ca-certificates tzdata && \
    ln -fs /usr/share/zoneinfo/Asia/Kolkata /etc/localtime && \
    echo "Asia/Kolkata" > /etc/timezone && \
    dpkg-reconfigure -f noninteractive tzdata && \
    rm -rf /var/cache/apt/*

# Set the working directory and copy necessary files
WORKDIR /root/
COPY --from=builder /app/main .
COPY --from=builder /opt/oracle /opt/oracle

# Set Oracle Instant Client environment variables
ENV LD_LIBRARY_PATH=/opt/oracle/instantclient:$LD_LIBRARY_PATH
ENV PATH=$PATH:/opt/oracle/instantclient

# Copy environment and configuration files
COPY .env /root/.env
COPY ./sharedUtilities/config /root/sharedUtilities/config


# Expose application port
EXPOSE 3008

# Run the application
CMD ["./main"]
