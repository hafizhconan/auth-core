#!/usr/bin/env bash

set -e  # Exit on error

# Define project name for isolation
PROJECT_NAME="auth-core"

# Get the directory where the script is located
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

# Check if .env file exists
if [ ! -f ".env" ]; then
    echo "Error: .env file not found in $(pwd)"
    echo "Please ensure .env file exists in the project root directory"
    exit 1
fi

# Verify .env file is readable
if [ ! -r ".env" ]; then
    echo "Error: .env file exists but is not readable"
    exit 1
fi

echo "Found .env file in $(pwd)"
echo "Stopping and removing containers for this project..."

# Stop and remove containers for this project only
docker compose -p $PROJECT_NAME -f docker-compose-stag.yml down

# Remove the image
docker image rm auth-core 2>/dev/null || true

echo "Starting containers with .env file..."
# Start the containers
docker compose -p $PROJECT_NAME -f docker-compose-stag.yml up -d --build

echo "Build completed successfully"