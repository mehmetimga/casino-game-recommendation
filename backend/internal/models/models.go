package models

import (
	"time"

	"github.com/google/uuid"
)

// User represents a user in the system
type User struct {
	UserID    uuid.UUID `json:"user_id" db:"user_id"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// UserPreferences represents user preferences
type UserPreferences struct {
	UserID           uuid.UUID `json:"user_id" db:"user_id"`
	Languages        []string  `json:"languages" db:"languages"`
	Providers        []string  `json:"providers" db:"providers"`
	Mechanics        []string  `json:"mechanics" db:"mechanics"`
	ExcludedThemes   []string  `json:"excluded_themes" db:"excluded_themes"`
	Jurisdictions    []string  `json:"jurisdictions" db:"jurisdictions"`
	Devices          []string  `json:"devices" db:"devices"`
	MaxAgeRating     string    `json:"max_age_rating" db:"max_age_rating"`
	DiscoveryBias    int       `json:"discovery_bias" db:"discovery_bias"`
	PopularityWeight int       `json:"popularity_weight" db:"popularity_weight"`
	UpdatedAt        time.Time `json:"updated_at" db:"updated_at"`
}

// UserEvent represents a user interaction event
type UserEvent struct {
	UserID    uuid.UUID `json:"user_id" db:"user_id"`
	GameID    string    `json:"game_id" db:"game_id"`
	EventType string    `json:"event_type" db:"event_type"`
	Value     float64   `json:"value" db:"value"`
	Timestamp time.Time `json:"ts" db:"ts"`
}

// Game represents a game in the catalog
type Game struct {
	GameID        string           `json:"game_id"`
	Title         string           `json:"title"`
	Provider      string           `json:"provider"`
	Mechanics     []string         `json:"mechanics"`
	FeatureTags   []string         `json:"feature_tags"`
	ThemeTags     []string         `json:"theme_tags"`
	Volatility    string           `json:"volatility"`
	RTP           float64          `json:"rtp"`
	Devices       []string         `json:"devices"`
	Jurisdictions []string         `json:"jurisdictions"`
	Languages     []string         `json:"languages"`
	AgeRating     string           `json:"age_rating"`
	ReleaseDate   string           `json:"release_date"`
	Popularity    float64          `json:"popularity"`
	Availability  GameAvailability `json:"availability"`
	ImageURL      string           `json:"image_url,omitempty"`
	Score         float64          `json:"score,omitempty"`
}

// GameAvailability represents game availability constraints
type GameAvailability struct {
	Countries []string   `json:"countries"`
	StartAt   *time.Time `json:"start_at"`
	EndAt     *time.Time `json:"end_at"`
}

// RecommendationRow represents a row of recommendations
type RecommendationRow struct {
	Title  string `json:"title"`
	Reason string `json:"reason"`
	Items  []Game `json:"items"`
}

// HomeRecommendations represents the home page recommendations
type HomeRecommendations struct {
	Rows []RecommendationRow `json:"rows"`
}

// EventRequest represents the request body for event ingestion
type EventRequest struct {
	UserID    string    `json:"user_id" binding:"required"`
	GameID    string    `json:"game_id" binding:"required"`
	EventType string    `json:"event_type" binding:"required"`
	Value     float64   `json:"value"`
	Timestamp time.Time `json:"ts"`
}

// HomeRequest represents the request for home recommendations
type HomeRequest struct {
	UserID string `json:"user_id" binding:"required"`
	Limit  int    `json:"limit"`
}

// SimilarRequest represents the request for similar game recommendations
type SimilarRequest struct {
	UserID string `json:"user_id" binding:"required"`
	GameID string `json:"game_id" binding:"required"`
	Limit  int    `json:"limit"`
}

// UserProfileVector represents cached user profile vector
type UserProfileVector struct {
	UserID         uuid.UUID `json:"user_id" db:"user_id"`
	SumVector      []float32 `json:"sum_vec" db:"sum_vec"`
	SumWeight      float64   `json:"sum_weight" db:"sum_weight"`
	HistoryGameIDs []string  `json:"history_game_ids" db:"history_game_ids"`
	LastUpdated    time.Time `json:"last_updated" db:"last_updated"`
}

// Constants for event types
const (
	EventTypeOpen       = "open"
	EventTypeSpin       = "spin"
	EventTypeSessionEnd = "session_end"
	EventTypeLike       = "like"
	EventTypeDislike    = "dislike"
	EventTypeBounce5s   = "bounce_5s"
	EventTypeFavAdd     = "fav_add"
	EventTypeFavRemove  = "fav_remove"
)

// Event weights for profile calculation
var EventWeights = map[string]float64{
	EventTypeLike:       3.0,
	EventTypeFavAdd:     2.0,
	EventTypeSessionEnd: 2.0,
	EventTypeSpin:       1.0,
	EventTypeOpen:       0.5,
	EventTypeBounce5s:   -2.0,
	EventTypeDislike:    -3.0,
	EventTypeFavRemove:  -1.0,
}

// DecayLambda for time-based decay
const DecayLambda = 0.02
