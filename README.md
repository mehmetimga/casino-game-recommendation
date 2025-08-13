# Casino Game Recommendation System

A production-ready casino lobby application with AI-powered game recommendations, built with Go backend, Flutter frontend, Qdrant vector database, PostgreSQL, and Redis.

## Features

- **Smart Recommendations**: 
  - Content-based filtering ("Because you played...")
  - Collaborative filtering ("Players like you also played...")
  - Fresh & popular games discovery
- **User Preferences**: Customizable discovery bias, popularity weight, filters
- **Responsible Gaming**: Session timers, reality checks, cool-off periods, self-exclusion
- **Real-time Events**: Track user interactions for continuous profile improvement
- **Multi-platform**: Flutter app supports Android, iOS, Web, and Desktop

## Architecture

```
┌─────────────┐     ┌─────────────┐     ┌─────────────┐
│   Flutter   │────▶│  Go Backend │────▶│   Qdrant    │
│   Frontend  │     │   (Gin)     │     │  (Vectors)  │
└─────────────┘     └─────────────┘     └─────────────┘
                           │                     
                           ▼                     
                    ┌─────────────┐     ┌─────────────┐
                    │ PostgreSQL  │     │    Redis    │
                    │  (Events)   │     │   (Cache)   │
                    └─────────────┘     └─────────────┘
```

## Quick Start

### Prerequisites

- Docker & Docker Compose
- Go 1.22+ (for local development)
- Flutter 3.4+ (for local development)
- Python 3.8+ (for ETL script)

### 1. Clone the Repository

```bash
git clone <repository-url>
cd casino-game-recommendation
```

### 2. Start All Services with Docker

```bash
# Start all services (PostgreSQL, Redis, Qdrant, Backend, Frontend)
docker-compose up -d

# Check service health
docker-compose ps
```

Services will be available at:
- Backend API: http://localhost:8080
- Frontend Web: http://localhost:3000
- Qdrant Dashboard: http://localhost:6333/dashboard
- PostgreSQL: localhost:5432
- Redis: localhost:6379

### 3. Index Game Data

First, install Python dependencies:

```bash
cd etl
python3 -m venv venv
source venv/bin/activate  # On Windows: venv\Scripts\activate
pip install -r requirements.txt
```

Then run the indexing script:

```bash
python index_games.py
```

This will:
- Create Qdrant collections for games and users
- Generate text embeddings for 50+ sample games
- Index them for vector similarity search

### 4. Access the Application

Open http://localhost:3000 in your browser to see the Flutter web app.

Default demo user ID: `11111111-1111-1111-1111-111111111111`

## API Endpoints

### Health Check
```bash
curl http://localhost:8080/healthz
```

### Set User Preferences
```bash
curl -X POST http://localhost:8080/prefs/11111111-1111-1111-1111-111111111111 \
  -H 'Content-Type: application/json' \
  -d '{
    "languages": ["en", "es"],
    "providers": ["NetEnt", "PragmaticPlay"],
    "mechanics": ["slots"],
    "discovery_bias": 30,
    "popularity_weight": 25
  }'
```

### Send Events
```bash
# Like a game
curl -X POST http://localhost:8080/event \
  -H 'Content-Type: application/json' \
  -d '{
    "user_id": "11111111-1111-1111-1111-111111111111",
    "game_id": "g_book_of_sun",
    "event_type": "like"
  }'

# Record gameplay
curl -X POST http://localhost:8080/event \
  -H 'Content-Type: application/json' \
  -d '{
    "user_id": "11111111-1111-1111-1111-111111111111",
    "game_id": "g_wolf_gold",
    "event_type": "spin",
    "value": 20
  }'
```

### Get Recommendations
```bash
curl -X POST http://localhost:8080/recommend/home \
  -H 'Content-Type: application/json' \
  -d '{
    "user_id": "11111111-1111-1111-1111-111111111111",
    "limit": 24
  }'
```

### Get Similar Games
```bash
curl -X POST http://localhost:8080/recommend/similar \
  -H 'Content-Type: application/json' \
  -d '{
    "user_id": "11111111-1111-1111-1111-111111111111",
    "game_id": "g_book_of_sun",
    "limit": 12
  }'
```

## Development

### Backend Development

```bash
cd backend
go mod download
go run cmd/main.go
```

Environment variables:
- `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`
- `REDIS_URL`
- `QDRANT_URL`, `QDRANT_COLLECTION_GAMES`, `QDRANT_COLLECTION_USERS`
- `PORT` (default: 8080)

### Frontend Development

```bash
cd frontend
flutter pub get

# Run on web
flutter run -d chrome

# Run on mobile
flutter run

# Build for production
flutter build web --release
```

### Database Management

Access PostgreSQL:
```bash
docker exec -it casino-postgres psql -U casino_user -d casino_db
```

Common queries:
```sql
-- View recent events
SELECT * FROM user_events ORDER BY ts DESC LIMIT 10;

-- Check user preferences
SELECT * FROM user_prefs;

-- View user profile vectors
SELECT user_id, sum_weight, array_length(history_game_ids, 1) as games_played 
FROM user_profile_vectors;
```

## Configuration

### Recommendation Weights

Edit weights in `backend/internal/models/models.go`:
```go
var EventWeights = map[string]float64{
    EventTypeLike:       3.0,
    EventTypeFavAdd:     2.0,
    EventTypeSessionEnd: 2.0,
    EventTypeSpin:       1.0,
    EventTypeOpen:       0.5,
    EventTypeBounce5s:   -2.0,
    EventTypeDislike:    -3.0,
}
```

### Vector Search Parameters

Adjust in `backend/internal/services/recommendation.go`:
```go
Params: map[string]interface{}{
    "ef": 128,  // Increase for better quality, decrease for speed
}
```

## Testing

### Backend Tests
```bash
cd backend
go test ./...
```

### Frontend Tests
```bash
cd frontend
flutter test
```

### Load Testing
```bash
# Install k6
brew install k6  # or download from https://k6.io

# Run load test
k6 run scripts/load-test.js
```

## Deployment

### Production Considerations

1. **Security**:
   - Enable TLS/SSL for all services
   - Use proper JWT authentication
   - Implement rate limiting
   - Sanitize user inputs

2. **Performance**:
   - Enable Redis caching
   - Optimize Qdrant HNSW parameters
   - Use CDN for static assets
   - Implement database connection pooling

3. **Monitoring**:
   - Set up Prometheus metrics
   - Configure structured logging
   - Implement distributed tracing
   - Set up alerts for key metrics

4. **Backup**:
   - Regular PostgreSQL backups
   - Qdrant snapshots
   - Redis persistence

### Environment Variables for Production

```env
# Backend
GIN_MODE=release
DB_SSL_MODE=require
REDIS_PASSWORD=<secure-password>
JWT_SECRET=<secure-secret>

# Qdrant
QDRANT_API_KEY=<api-key>
QDRANT_EF_SEARCH=256
QDRANT_M=32

# Frontend
API_BASE_URL=https://api.yourdomain.com
```

## Troubleshooting

### Common Issues

1. **Backend won't start**:
   - Check if all services are running: `docker-compose ps`
   - Check logs: `docker-compose logs backend`
   - Ensure database migrations ran: Check `scripts/init.sql`

2. **No recommendations showing**:
   - Ensure games are indexed: Run `python etl/index_games.py`
   - Check Qdrant: http://localhost:6333/dashboard
   - Verify user exists in database

3. **Flutter build fails**:
   - Clear cache: `flutter clean`
   - Update dependencies: `flutter pub get`
   - Check Flutter version: `flutter --version`

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request
