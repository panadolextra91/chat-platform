#!/bin/bash

# Simple run script that loads environment variables and starts the server
# This is optional since the Go code now auto-loads .env.local

echo "Starting Go Messenger Server..."
echo "Loading environment variables from .env.local..."

# Load environment variables (backup method)
if [ -f .env.local ]; then
    export $(cat .env.local | grep -v '^#' | xargs)
    echo "✓ Environment variables loaded"
else
    echo "⚠ Warning: .env.local not found. Make sure environment variables are set."
fi

# Run the server
go run cmd/server/main.go "$@"

