FROM alpine:latest

# Add ca-certificates and debugging/networking tools
RUN apk --no-cache add \
    ca-certificates \
    tcpdump \
    curl \
    wget \
    netcat-openbsd \
    bind-tools \
    iproute2 \
    iputils \
    strace \
    busybox-extras

# Install grpcurl
RUN wget -O /tmp/grpcurl.tar.gz https://github.com/fullstorydev/grpcurl/releases/download/v1.9.3/grpcurl_1.9.3_linux_x86_64.tar.gz && \
    tar -xzf /tmp/grpcurl.tar.gz -C /usr/local/bin grpcurl && \
    rm /tmp/grpcurl.tar.gz && \
    chmod +x /usr/local/bin/grpcurl

# Copy the Linux binary
COPY clientModule-linux-amd64 /usr/local/bin/clientModule

# Make it executable
RUN chmod +x /usr/local/bin/clientModule

# Keep container running
CMD ["sleep", "infinity"]
