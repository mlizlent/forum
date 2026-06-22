#!/bin/bash

set -e

echo "Stopping existing containers..."
docker compose down

echo "Rebuilding images..."
docker compose build --no-cache

echo "Starting containers..."
docker compose up
