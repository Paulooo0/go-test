#!/bin/bash

# Database setup script for Docker
# This script starts PostgreSQL and seeds the database

set -e

echo "🐳 Starting PostgreSQL with Docker..."
echo "════════════════════════════════════════════"
echo ""

# Check if docker is running
if ! docker info > /dev/null 2>&1; then
    echo "❌ Docker is not running. Please start Docker and try again."
    exit 1
fi

# Check if container is already running
if docker ps | grep -q school_mgmt_db; then
    echo "⚠️  PostgreSQL container is already running"
    echo "   Removing and restarting..."
    docker-compose down
fi

# Start Docker Compose
echo "Starting PostgreSQL container..."
docker-compose up -d

# Wait for PostgreSQL to be ready
echo ""
echo "⏳ Waiting for PostgreSQL to be ready..."
sleep 5

# Check if DB is ready
MAX_ATTEMPTS=30
ATTEMPT=0

while [ $ATTEMPT -lt $MAX_ATTEMPTS ]; do
    if docker exec school_mgmt_db pg_isready -U postgres > /dev/null 2>&1; then
        echo "✅ PostgreSQL is ready!"
        break
    fi
    ATTEMPT=$((ATTEMPT + 1))
    sleep 1
done

if [ $ATTEMPT -eq $MAX_ATTEMPTS ]; then
    echo "❌ PostgreSQL failed to start"
    exit 1
fi

echo ""
echo "🌱 Seeding database..."
echo "════════════════════════════════════════════"

# Run SQL files to seed the database
echo "Creating tables..."
docker exec -i school_mgmt_db psql -U postgres -d school_mgmt < seed_db/tables.sql

echo "Seeding data..."
docker exec -i school_mgmt_db psql -U postgres -d school_mgmt < seed_db/seed-db.sql

echo ""
echo "✅ Database setup complete!"
echo ""
echo "════════════════════════════════════════════"
echo "📊 PostgreSQL Information:"
echo "════════════════════════════════════════════"
echo "Host: localhost"
echo "Port: 5432"
echo "User: postgres"
echo "Password: postgres"
echo "Database: school_mgmt"
echo ""
echo "Connection string:"
echo "postgresql://postgres:postgres@localhost:5432/school_mgmt"
echo ""
echo "🛑 To stop the database:"
echo "   docker-compose down"
echo ""
echo "🔄 To view logs:"
echo "   docker-compose logs -f"
echo ""
echo "✅ Ready to start the backend and Go service!"
