FROM alpine:latest

# Add ca-certificates for TLS connections
RUN apk --no-cache add ca-certificates

# Copy the Linux binary
COPY clientModule-linux-amd64 /usr/local/bin/clientModule

# Make it executable
RUN chmod +x /usr/local/bin/clientModule

# Keep container running
CMD ["sleep", "infinity"]
