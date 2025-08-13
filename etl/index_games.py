#!/usr/bin/env python3
"""
ETL script to index games into Qdrant vector database
"""

import json
import os
import sys
from typing import List, Dict, Any
from datetime import datetime

from dotenv import load_dotenv
from qdrant_client import QdrantClient
from qdrant_client.models import Distance, VectorParams, PointStruct
from sentence_transformers import SentenceTransformer

# Load environment variables
load_dotenv()

# Configuration
QDRANT_URL = os.getenv("QDRANT_URL", "http://localhost:6333")
COLLECTION_NAME = os.getenv("QDRANT_COLLECTION_GAMES", "games")
VECTOR_SIZE = 384
VECTOR_NAME = "text"

# Initialize sentence transformer
print("Loading sentence transformer model...")
model = SentenceTransformer('sentence-transformers/all-MiniLM-L6-v2')

def create_collection(client: QdrantClient):
    """Create or recreate the games collection"""
    try:
        # Delete existing collection if it exists
        client.delete_collection(collection_name=COLLECTION_NAME)
        print(f"Deleted existing collection: {COLLECTION_NAME}")
    except:
        pass
    
    # Create new collection
    client.create_collection(
        collection_name=COLLECTION_NAME,
        vectors_config={
            VECTOR_NAME: VectorParams(size=VECTOR_SIZE, distance=Distance.COSINE)
        }
    )
    print(f"Created collection: {COLLECTION_NAME}")

def generate_text_embedding(game: Dict[str, Any]) -> List[float]:
    """Generate text embedding for a game"""
    # Combine relevant text fields
    text_parts = []
    
    # Title and provider
    text_parts.append(game.get("title", ""))
    text_parts.append(game.get("provider", ""))
    
    # Mechanics
    mechanics = game.get("mechanics", [])
    if mechanics:
        text_parts.append("mechanics: " + " ".join(mechanics))
    
    # Features
    features = game.get("feature_tags", [])
    if features:
        text_parts.append("features: " + " ".join(features))
    
    # Themes
    themes = game.get("theme_tags", [])
    if themes:
        text_parts.append("themes: " + " ".join(themes))
    
    # Volatility
    volatility = game.get("volatility", "")
    if volatility:
        text_parts.append(f"volatility: {volatility}")
    
    # Combine all text
    combined_text = " ".join(filter(None, text_parts))
    
    # Generate embedding
    embedding = model.encode(combined_text, normalize_embeddings=True)
    return embedding.tolist()

def index_games(client: QdrantClient, games: List[Dict[str, Any]]):
    """Index games into Qdrant"""
    points = []
    
    for i, game in enumerate(games):
        print(f"Processing game {i+1}/{len(games)}: {game.get('title', 'Unknown')}")
        
        # Generate embedding
        embedding = generate_text_embedding(game)
        
        # Create point with numeric ID (hash of game_id)
        # Use a simple hash function to convert string ID to integer
        point_id = abs(hash(game["game_id"])) % (10 ** 9)
        
        # Create point
        point = PointStruct(
            id=point_id,
            vector={VECTOR_NAME: embedding},
            payload=game
        )
        points.append(point)
        
        # Upload in batches
        if len(points) >= 100:
            client.upsert(
                collection_name=COLLECTION_NAME,
                points=points
            )
            print(f"Uploaded batch of {len(points)} games")
            points = []
    
    # Upload remaining points
    if points:
        client.upsert(
            collection_name=COLLECTION_NAME,
            points=points
        )
        print(f"Uploaded final batch of {len(points)} games")
    
    print(f"Successfully indexed {len(games)} games")

def create_user_collection(client: QdrantClient):
    """Create the users collection"""
    try:
        client.delete_collection(collection_name="users")
        print("Deleted existing users collection")
    except:
        pass
    
    client.create_collection(
        collection_name="users",
        vectors_config={
            "profile_text": VectorParams(size=VECTOR_SIZE, distance=Distance.COSINE)
        }
    )
    print("Created users collection")

def main():
    # Initialize Qdrant client
    print(f"Connecting to Qdrant at {QDRANT_URL}")
    client = QdrantClient(url=QDRANT_URL)
    
    # Check if seed file exists
    seed_file = "seed_games.json"
    if not os.path.exists(seed_file):
        print(f"Error: {seed_file} not found!")
        print("Creating sample seed file...")
        
        # Create sample seed data
        sample_games = [
            {
                "game_id": "g_book_of_sun",
                "title": "Book of Sun",
                "provider": "Amatic",
                "mechanics": ["slots", "book"],
                "feature_tags": ["free_spins", "expanding_symbols"],
                "theme_tags": ["egyptian", "adventure"],
                "volatility": "high",
                "rtp": 0.962,
                "devices": ["mobile", "desktop"],
                "jurisdictions": ["NJ", "PA", "CO", "ON", "LATAM_TRIAL"],
                "languages": ["en", "es", "tr"],
                "age_rating": "18+",
                "release_date": "2023-11-03",
                "popularity": 0.73,
                "image_url": "/assets/games/g_book_of_sun.jpg",
                "availability": {
                    "countries": ["TR", "DE", "CA"],
                    "start_at": "2023-10-01T00:00:00Z",
                    "end_at": None
                }
            },
            {
                "game_id": "g_wolf_gold",
                "title": "Wolf Gold",
                "provider": "PragmaticPlay",
                "mechanics": ["slots", "jackpot"],
                "feature_tags": ["free_spins", "money_respin", "jackpot"],
                "theme_tags": ["animals", "nature", "western"],
                "volatility": "medium",
                "rtp": 0.96,
                "devices": ["mobile", "desktop"],
                "jurisdictions": ["NJ", "PA", "MI", "WV"],
                "languages": ["en", "es", "pt"],
                "age_rating": "18+",
                "release_date": "2017-04-01",
                "popularity": 0.92,
                "image_url": "/assets/games/g_wolf_gold.jpg",
                "availability": {
                    "countries": ["US", "CA", "UK"],
                    "start_at": "2017-04-01T00:00:00Z",
                    "end_at": None
                }
            },
            {
                "game_id": "g_starburst",
                "title": "Starburst",
                "provider": "NetEnt",
                "mechanics": ["slots"],
                "feature_tags": ["expanding_wilds", "both_ways_pay"],
                "theme_tags": ["space", "gems", "classic"],
                "volatility": "low",
                "rtp": 0.965,
                "devices": ["mobile", "desktop"],
                "jurisdictions": ["NJ", "PA", "MI", "CT", "WV"],
                "languages": ["en", "es", "de", "fr"],
                "age_rating": "18+",
                "release_date": "2012-11-01",
                "popularity": 0.95,
                "image_url": "/assets/games/g_starburst.jpg",
                "availability": {
                    "countries": ["US", "CA", "UK", "DE"],
                    "start_at": "2012-11-01T00:00:00Z",
                    "end_at": None
                }
            }
        ]
        
        # Generate more games with variations
        all_games = []
        providers = ["Amatic", "PragmaticPlay", "NetEnt", "Microgaming", "PlayNGo", "EGT"]
        mechanics_options = [["slots"], ["slots", "book"], ["slots", "jackpot"], ["roulette"], ["blackjack"], ["baccarat"]]
        themes_options = [["egyptian"], ["animals"], ["space"], ["fruit"], ["adventure"], ["mythology"], ["asian"]]
        volatilities = ["low", "medium", "high"]
        
        for i in range(50):
            game = {
                "game_id": f"g_game_{i}",
                "title": f"Game Title {i}",
                "provider": providers[i % len(providers)],
                "mechanics": mechanics_options[i % len(mechanics_options)],
                "feature_tags": ["free_spins"] if i % 2 == 0 else ["bonus_game"],
                "theme_tags": themes_options[i % len(themes_options)],
                "volatility": volatilities[i % len(volatilities)],
                "rtp": 0.94 + (i % 5) * 0.01,
                "devices": ["mobile", "desktop"],
                "jurisdictions": ["NJ", "PA"] if i % 2 == 0 else ["MI", "WV"],
                "languages": ["en", "es"],
                "age_rating": "18+",
                "release_date": f"2023-{(i % 12) + 1:02d}-01",
                "popularity": 0.5 + (i % 50) * 0.01,
                "image_url": f"/assets/games/g_game_{i}.jpg",
                "availability": {
                    "countries": ["US", "CA"],
                    "start_at": "2023-01-01T00:00:00Z",
                    "end_at": None
                }
            }
            all_games.append(game)
        
        # Add the sample games at the beginning
        all_games = sample_games + all_games
        
        with open(seed_file, 'w') as f:
            json.dump(all_games, f, indent=2)
        print(f"Created {seed_file} with {len(all_games)} games")
    
    # Load games from seed file
    with open(seed_file, 'r') as f:
        games = json.load(f)
    
    print(f"Loaded {len(games)} games from {seed_file}")
    
    # Create collections
    create_collection(client)
    create_user_collection(client)
    
    # Index games
    index_games(client, games)
    
    # Verify collection
    collection_info = client.get_collection(collection_name=COLLECTION_NAME)
    print(f"\nCollection info:")
    print(f"- Points count: {collection_info.points_count}")
    print(f"- Vectors count: {collection_info.vectors_count}")
    
    print("\nIndexing completed successfully!")

if __name__ == "__main__":
    main()
