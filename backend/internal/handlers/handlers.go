package handlers

import (
	"net/http"

	"github.com/casino/backend/internal/database"
	"github.com/casino/backend/internal/models"
	"github.com/casino/backend/internal/services"
	"github.com/casino/backend/internal/vector"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Handlers struct holds all handler dependencies
type Handlers struct {
	profileService   *services.ProfileService
	recommendService *services.RecommendationService
	eventService     *services.EventService
	db               *database.PostgresDB
	qdrant           *vector.QdrantClient
}

// NewHandlers creates a new handlers instance
func NewHandlers(
	profileService *services.ProfileService,
	recommendService *services.RecommendationService,
	eventService *services.EventService,
	db *database.PostgresDB,
	qdrant *vector.QdrantClient,
) *Handlers {
	return &Handlers{
		profileService:   profileService,
		recommendService: recommendService,
		eventService:     eventService,
		db:               db,
		qdrant:           qdrant,
	}
}

// HealthCheck handles health check requests
func (h *Handlers) HealthCheck(c *gin.Context) {
	// Check database connection
	if err := h.db.Pool.Ping(c); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "unhealthy",
			"error":  "database connection failed",
		})
		return
	}

	// Check Qdrant connection
	if err := h.qdrant.HealthCheck(c); err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status": "unhealthy",
			"error":  "qdrant connection failed",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "healthy",
	})
}

// SetPreferences handles preference updates
func (h *Handlers) SetPreferences(c *gin.Context) {
	userIDStr := c.Param("userID")

	// Parse user ID
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return
	}

	// Parse request body
	var prefs map[string]interface{}
	if err := c.ShouldBindJSON(&prefs); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	// Ensure user exists
	_, err = h.profileService.GetOrCreateUser(c, userIDStr)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create user"})
		return
	}

	// Update preferences
	if err := h.profileService.UpdateUserPreferences(c, userID, prefs); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update preferences"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "updated"})
}

// IngestEvent handles event ingestion
func (h *Handlers) IngestEvent(c *gin.Context) {
	var event models.EventRequest
	if err := c.ShouldBindJSON(&event); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	// Process event
	if err := h.eventService.ProcessEvent(c, event); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "processed"})
}

// RecommendHome handles home page recommendations
func (h *Handlers) RecommendHome(c *gin.Context) {
	var req models.HomeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	// Parse user ID
	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return
	}

	// Check if user is self-excluded
	isExcluded := c.GetHeader("X-RG-Self-Excluded") == "true"

	// Get recommendations
	recommendations, err := h.recommendService.GetHomeRecommendations(c, userID, req.Limit, isExcluded)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get recommendations"})
		return
	}

	c.JSON(http.StatusOK, recommendations)
}

// RecommendSimilar handles similar game recommendations
func (h *Handlers) RecommendSimilar(c *gin.Context) {
	var req models.SimilarRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	// Parse user ID
	userID, err := uuid.Parse(req.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return
	}

	// Get similar games
	games, err := h.recommendService.GetSimilarGames(c, userID, req.GameID, req.Limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get similar games"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"games": games,
	})
}

// GetGame handles game detail requests
func (h *Handlers) GetGame(c *gin.Context) {
	gameID := c.Param("id")

	// Search for game by game_id in payload
	filter := map[string]interface{}{
		"must": []map[string]interface{}{
			{
				"key": "game_id",
				"match": map[string]interface{}{
					"value": gameID,
				},
			},
		},
	}

	searchResp, err := h.qdrant.ScrollPoints(c, h.qdrant.CollectionGames, filter, 1)
	if err != nil || len(searchResp.Result) == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "game not found"})
		return
	}

	// Convert to game model
	game := convertPayloadToGame(gameID, searchResp.Result[0].Payload)

	// Get game statistics
	stats, err := h.eventService.GetGameStats(c, gameID)
	if err != nil {
		// Don't fail if we can't get stats
		stats = make(map[string]interface{})
	}

	c.JSON(http.StatusOK, gin.H{
		"game":  game,
		"stats": stats,
	})
}

// DebugProfile handles debug profile requests
func (h *Handlers) DebugProfile(c *gin.Context) {
	// Check if debug mode is enabled (in production, check admin flag)
	if c.GetHeader("X-Admin-Token") != "debug-token" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	userIDStr := c.Param("userID")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user ID"})
		return
	}

	// Get user preferences
	prefs, err := h.profileService.GetUserPreferences(c, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get preferences"})
		return
	}

	// Get user profile vector
	profile, err := h.profileService.GetUserProfileVector(c, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get profile vector"})
		return
	}

	// Get recent events
	events, err := h.eventService.GetUserEvents(c, userID, 100)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get events"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"preferences":    prefs,
		"profile_vector": profile,
		"recent_events":  events,
	})
}

// Reindex handles reindexing requests
func (h *Handlers) Reindex(c *gin.Context) {
	// Check if admin mode is enabled
	if c.GetHeader("X-Admin-Token") != "admin-token" {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	// This is a placeholder - in production, this would trigger a background job
	c.JSON(http.StatusOK, gin.H{
		"status": "reindex started",
		"note":   "Please run the ETL script to reindex games",
	})
}

// Helper function to convert payload to game
func convertPayloadToGame(gameID string, payload map[string]interface{}) models.Game {
	game := models.Game{
		GameID: gameID,
	}

	// Extract fields from payload
	if title, ok := payload["title"].(string); ok {
		game.Title = title
	}
	if provider, ok := payload["provider"].(string); ok {
		game.Provider = provider
	}
	if mechanics, ok := payload["mechanics"].([]interface{}); ok {
		game.Mechanics = make([]string, len(mechanics))
		for i, m := range mechanics {
			if str, ok := m.(string); ok {
				game.Mechanics[i] = str
			}
		}
	}
	if features, ok := payload["feature_tags"].([]interface{}); ok {
		game.FeatureTags = make([]string, len(features))
		for i, f := range features {
			if str, ok := f.(string); ok {
				game.FeatureTags[i] = str
			}
		}
	}
	if themes, ok := payload["theme_tags"].([]interface{}); ok {
		game.ThemeTags = make([]string, len(themes))
		for i, t := range themes {
			if str, ok := t.(string); ok {
				game.ThemeTags[i] = str
			}
		}
	}
	if volatility, ok := payload["volatility"].(string); ok {
		game.Volatility = volatility
	}
	if rtp, ok := payload["rtp"].(float64); ok {
		game.RTP = rtp
	}
	if popularity, ok := payload["popularity"].(float64); ok {
		game.Popularity = popularity
	}
	if imageURL, ok := payload["image_url"].(string); ok {
		game.ImageURL = imageURL
	}
	if devices, ok := payload["devices"].([]interface{}); ok {
		game.Devices = make([]string, len(devices))
		for i, d := range devices {
			if str, ok := d.(string); ok {
				game.Devices[i] = str
			}
		}
	}
	if languages, ok := payload["languages"].([]interface{}); ok {
		game.Languages = make([]string, len(languages))
		for i, l := range languages {
			if str, ok := l.(string); ok {
				game.Languages[i] = str
			}
		}
	}
	if jurisdictions, ok := payload["jurisdictions"].([]interface{}); ok {
		game.Jurisdictions = make([]string, len(jurisdictions))
		for i, j := range jurisdictions {
			if str, ok := j.(string); ok {
				game.Jurisdictions[i] = str
			}
		}
	}
	if ageRating, ok := payload["age_rating"].(string); ok {
		game.AgeRating = ageRating
	}
	if releaseDate, ok := payload["release_date"].(string); ok {
		game.ReleaseDate = releaseDate
	}

	// Handle availability
	if availability, ok := payload["availability"].(map[string]interface{}); ok {
		game.Availability = models.GameAvailability{}
		if countries, ok := availability["countries"].([]interface{}); ok {
			game.Availability.Countries = make([]string, len(countries))
			for i, c := range countries {
				if str, ok := c.(string); ok {
					game.Availability.Countries[i] = str
				}
			}
		}
	}

	return game
}
