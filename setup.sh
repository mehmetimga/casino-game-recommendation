#!/bin/bash

echo "🎰 Casino Game Recommendation System Setup"
echo "========================================="

# Check if Docker is installed
if ! command -v docker &> /dev/null; then
    echo "❌ Docker is not installed. Please install Docker first."
    exit 1
fi

# Check if Docker Compose is installed
if ! command -v docker-compose &> /dev/null; then
    echo "❌ Docker Compose is not installed. Please install Docker Compose first."
    exit 1
fi

echo "✅ Docker and Docker Compose are installed"

# Start services
echo ""
echo "📦 Starting all services..."
docker-compose up -d

# Wait for services to be ready
echo ""
echo "⏳ Waiting for services to be healthy..."
sleep 15

# Check service health
echo ""
echo "🔍 Checking service health..."
docker-compose ps

# Index games
echo ""
echo "🎮 Indexing games into Qdrant..."
cd etl
if [ ! -d "venv" ]; then
    python3 -m venv venv
fi
source venv/bin/activate 2>/dev/null || . venv/Scripts/activate 2>/dev/null
pip install -q -r requirements.txt
python index_games.py
cd ..

echo ""
echo "✅ Setup complete!"
echo ""
echo "🌐 Services are available at:"
echo "   - Frontend: http://localhost:3000"
echo "   - Backend API: http://localhost:8080"
echo "   - Qdrant Dashboard: http://localhost:6333/dashboard"
echo ""
echo "📖 Check the README.md for API examples and more information"
echo ""
echo "🚀 To stop all services, run: docker-compose down"
