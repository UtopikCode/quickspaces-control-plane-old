FROM mcr.microsoft.com/devcontainers/go:1.25

# Install Docker CLI
RUN apt-get update && apt-get install -y \
    docker.io \
    && rm -rf /var/lib/apt/lists/*
