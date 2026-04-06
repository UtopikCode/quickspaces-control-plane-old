#!/usr/bin/env bash

echo "=========================================="
echo "🚀 Starting Quickspaces Control Plane"
echo "=========================================="

# Download Go dependencies
echo ""
echo "📦 Downloading Go modules..."
go mod download
echo "✅ Go modules ready"

# Wait for PostgreSQL port to be open
echo ""
echo "⏳ Waiting for PostgreSQL to be ready..."
max_attempts=30
attempt=0
while [ $attempt -lt $max_attempts ]; do
  if timeout 1 bash -c "cat < /dev/null > /dev/tcp/localhost/5432" 2>/dev/null || \
     timeout 1 bash -c "cat < /dev/null > /dev/tcp/postgres/5432" 2>/dev/null; then
    echo "✅ PostgreSQL is ready"
    break
  fi
  attempt=$((attempt + 1))
  if [ $attempt -eq $max_attempts ]; then
    echo "⚠️  PostgreSQL took longer than expected, but continuing..."
    break
  fi
  echo "   Attempt $attempt/$max_attempts..."
  sleep 1
done

echo ""
echo "=========================================="
echo "✨ Dev environment is READY!"
echo "=========================================="
echo ""
echo "📝 Services available:"
echo "   • PostgreSQL:     localhost:5432"
echo "   • API Server:     localhost:8080"
echo ""
echo "📚 Next steps:"
echo "   • Run: make build   # Build the binary"
echo "   • Run: make run     # Start the server"
echo ""
