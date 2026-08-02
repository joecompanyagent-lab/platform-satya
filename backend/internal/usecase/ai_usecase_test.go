package usecase_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/satya-platform/satya-backend/internal/domain"
	"github.com/satya-platform/satya-backend/internal/usecase"
)

func TestAIUseCase_GenerateArticle5W1H_Success(t *testing.T) {
	tenantID := uuid.New()

	sub := &domain.TenantSubscription{
		SubscriptionID: uuid.New(),
		TenantID:       tenantID,
		PlanTier:       "PRO",
		AITokenQuota:   10000,
		AITokensUsed:   1000,
		ExpiresAt:      time.Now().Add(30 * 24 * time.Hour),
		IsActive:       true,
	}

	flag := &domain.TenantFeatureFlag{
		FlagID:     uuid.New(),
		TenantID:   tenantID,
		FeatureKey: "SATYA_WRITER_AI",
		IsEnabled:  true,
	}

	mockRepo := &mockTenantRepo{
		subscriptions: map[uuid.UUID]*domain.TenantSubscription{tenantID: sub},
		featureFlags: map[string]*domain.TenantFeatureFlag{
			tenantID.String() + ":SATYA_WRITER_AI": flag,
		},
	}

	aiUC := usecase.NewAIUseCase(mockRepo)

	input := domain.ArticleGenerationInput{
		TenantID: tenantID,
		Topic:    "Penyaluran Bantuan Stunting Posyandu Desa",
		BulletPoints: []string{
			"Pembagian vitamin dan makanan tambahan untuk 50 balita",
			"Kegiatan dipimpin oleh Kepala Desa dan Kader Kesehatan",
		},
		Who:   "Kader Posyandu & Pemerintah Desa",
		What:  "Penyaluran Makanan Tambahan & Vitamin Balita",
		Where: "Balai Desa Satya",
		When:  "Minggu, 02 Agustus 2026",
		Why:   "Menurunkan angka stunting dan meningkatkan gizi balita",
		How:   "Pemeriksaan gratis dan pembagian paket nutrisi",
	}

	res, err := aiUC.GenerateArticle5W1H(input)
	if err != nil {
		t.Fatalf("Expected article generation to succeed, got error: %v", err)
	}

	if res.Title == "" {
		t.Errorf("Expected title to be non-empty")
	}

	if res.TokensUsed != 500 {
		t.Errorf("Expected 500 tokens used, got %d", res.TokensUsed)
	}

	if sub.AITokensUsed != 1500 {
		t.Errorf("Expected AI tokens used to be updated to 1500, got %d", sub.AITokensUsed)
	}
}

func TestAIUseCase_GenerateArticle5W1H_QuotaExceeded(t *testing.T) {
	tenantID := uuid.New()

	sub := &domain.TenantSubscription{
		SubscriptionID: uuid.New(),
		TenantID:       tenantID,
		PlanTier:       "BASIC",
		AITokenQuota:   1000,
		AITokensUsed:   900, // Only 100 left, but article requires 500
		ExpiresAt:      time.Now().Add(30 * 24 * time.Hour),
		IsActive:       true,
	}

	mockRepo := &mockTenantRepo{
		subscriptions: map[uuid.UUID]*domain.TenantSubscription{tenantID: sub},
	}

	aiUC := usecase.NewAIUseCase(mockRepo)

	input := domain.ArticleGenerationInput{
		TenantID:     tenantID,
		Topic:        "Rapat Musrenbangdesa",
		BulletPoints: []string{"Pembahasan RKPDes 2027"},
	}

	_, err := aiUC.GenerateArticle5W1H(input)
	if err == nil {
		t.Fatalf("Expected quota exceeded error, got nil")
	}
}

func TestAIUseCase_OptimizeMediaMetadata(t *testing.T) {
	mockRepo := &mockTenantRepo{}
	aiUC := usecase.NewAIUseCase(mockRepo)

	input := domain.ImageOptimizationInput{
		TenantID:    uuid.New(),
		OriginalURL: "https://cdn.satya.desa.id/images/kegiatan-desa.jpg",
		TargetWidth: 800,
		Format:      "webp",
	}

	res, err := aiUC.OptimizeMediaMetadata(input)
	if err != nil {
		t.Fatalf("Expected media optimization to succeed, got: %v", err)
	}

	if res.Format != "webp" {
		t.Errorf("Expected format 'webp', got '%s'", res.Format)
	}

	if res.Width != 800 {
		t.Errorf("Expected width 800, got %d", res.Width)
	}
}

func TestAIUseCase_GenerateSEOMetadata(t *testing.T) {
	mockRepo := &mockTenantRepo{}
	aiUC := usecase.NewAIUseCase(mockRepo)

	input := domain.SEOInput{
		TenantID: uuid.New(),
		Title:    "Pelayanan Digital Surat Keterangan Desa",
		Content:  "Pemerintah Desa Satya secara resmi meluncurkan layanan pembuatan surat keterangan desa secara online melalui platform terpadu.",
		Keywords: []string{"suratdesa", "layananonline", "satyadigital"},
	}

	res, err := aiUC.GenerateSEOMetadata(input)
	if err != nil {
		t.Fatalf("Expected SEO metadata generation to succeed, got: %v", err)
	}

	if res.MetaTitle == "" || res.MetaDescription == "" {
		t.Errorf("Expected MetaTitle and MetaDescription to be non-empty")
	}

	if len(res.FocusKeywords) != 3 {
		t.Errorf("Expected 3 focus keywords, got %d", len(res.FocusKeywords))
	}
}
