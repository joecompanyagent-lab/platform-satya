package domain

import (
	"time"

	"github.com/google/uuid"
)

// ArticleGenerationInput represents input for Satya Writer AI (5W+1H Bullets-to-Article)
type ArticleGenerationInput struct {
	TenantID   uuid.UUID `json:"tenant_id" binding:"required"`
	Topic      string    `json:"topic" binding:"required"`
	BulletPoints []string `json:"bullet_points" binding:"required"`
	Who        string    `json:"who,omitempty"`
	What       string    `json:"what,omitempty"`
	Where      string    `json:"where,omitempty"`
	When       string    `json:"when,omitempty"`
	Why        string    `json:"why,omitempty"`
	How        string    `json:"how,omitempty"`
	TargetTone string    `json:"target_tone,omitempty"` // e.g., "FORMAL", "INFORMATIVE", "PRESS_RELEASE"
}

// ArticleOutput represents generated 5W+1H structured article
type ArticleOutput struct {
	Title        string    `json:"title"`
	Headline     string    `json:"headline"`
	Content5W1H  string    `json:"content_5w1h"`
	EstimatedRead int      `json:"estimated_read_minutes"`
	TokensUsed   int       `json:"tokens_used"`
	GeneratedAt  time.Time `json:"generated_at"`
}

// ImageOptimizationInput represents input for Satya Media AI
type ImageOptimizationInput struct {
	TenantID     uuid.UUID `json:"tenant_id" binding:"required"`
	OriginalURL  string    `json:"original_url" binding:"required"`
	TargetWidth  int       `json:"target_width,omitempty"`
	TargetHeight int       `json:"target_height,omitempty"`
	Format       string    `json:"format,omitempty"` // e.g. "webp", "jpg"
}

// ImageOptimizationOutput represents output for Satya Media AI
type ImageOptimizationOutput struct {
	OptimizedURL string `json:"optimized_url"`
	Format       string `json:"format"`
	Width        int    `json:"width"`
	Height       int    `json:"height"`
	SavedBytes   int64  `json:"saved_bytes"`
	TokensUsed   int    `json:"tokens_used"`
}

// SEOInput represents input for Satya SEO AI
type SEOInput struct {
	TenantID uuid.UUID `json:"tenant_id" binding:"required"`
	Title    string    `json:"title" binding:"required"`
	Content  string    `json:"content" binding:"required"`
	Keywords []string  `json:"keywords,omitempty"`
}

// SEOOutput represents output for Satya SEO AI
type SEOOutput struct {
	MetaTitle       string   `json:"meta_title"`
	MetaDescription string   `json:"meta_description"`
	FocusKeywords   []string `json:"focus_keywords"`
	OGTitle         string   `json:"og_title"`
	OGDescription   string   `json:"og_description"`
	TokensUsed      int      `json:"tokens_used"`
}

type AITokenUsageLog struct {
	LogID      uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"log_id"`
	TenantID   uuid.UUID `gorm:"type:uuid;not null" json:"tenant_id"`
	Feature    string    `gorm:"type:varchar(50);not null" json:"feature"` // WRITER_AI, MEDIA_AI, SEO_AI
	TokensUsed int       `gorm:"type:int;not null" json:"tokens_used"`
	CreatedAt  time.Time `gorm:"type:timestamptz;not null;default:CURRENT_TIMESTAMP" json:"created_at"`
}

func (AITokenUsageLog) TableName() string {
	return "ai_token_usage_logs"
}
