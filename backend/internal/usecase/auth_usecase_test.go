package usecase_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/satya-platform/satya-backend/internal/domain"
	"github.com/satya-platform/satya-backend/internal/usecase"
	"golang.org/x/crypto/bcrypt"
)

type mockUserRepo struct {
	users map[string]*domain.UserAccount
}

func (m *mockUserRepo) FindByUsername(username string) (*domain.UserAccount, error) {
	if u, ok := m.users[username]; ok {
		return u, nil
	}
	return nil, errors.New("user not found")
}

func (m *mockUserRepo) FindByID(id uuid.UUID) (*domain.UserAccount, error) {
	for _, u := range m.users {
		if u.UserID == id {
			return u, nil
		}
	}
	return nil, errors.New("user not found")
}

func (m *mockUserRepo) Create(user *domain.UserAccount) error {
	m.users[user.Username] = user
	return nil
}

func TestAuthUseCase_LoginSuccess(t *testing.T) {
	password := "SecretPass123!"
	hashed, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	user := &domain.UserAccount{
		UserID:       uuid.New(),
		Username:     "admin_satya",
		Email:        "admin@satya.id",
		PasswordHash: string(hashed),
		FullName:     "Admin Satya",
		Role:         "SYSTEM_ADMIN",
		IsActive:     true,
	}

	userRepo := &mockUserRepo{users: map[string]*domain.UserAccount{"admin_satya": user}}
	jwtSecret := "satya_jwt_super_secret_key_2026"

	authUC := usecase.NewAuthUseCase(userRepo, jwtSecret)

	res, err := authUC.Login(usecase.LoginInput{
		Username: "admin_satya",
		Password: password,
	})

	if err != nil {
		t.Fatalf("Expected login to succeed, got: %v", err)
	}

	if res.AccessToken == "" {
		t.Errorf("Expected access token to be non-empty")
	}

	if res.TokenType != "Bearer" {
		t.Errorf("Expected token type 'Bearer', got '%s'", res.TokenType)
	}
}

func TestAuthUseCase_InvalidPassword(t *testing.T) {
	hashed, _ := bcrypt.GenerateFromPassword([]byte("CorrectPassword"), bcrypt.DefaultCost)

	user := &domain.UserAccount{
		UserID:       uuid.New(),
		Username:     "operator",
		PasswordHash: string(hashed),
		IsActive:     true,
	}

	userRepo := &mockUserRepo{users: map[string]*domain.UserAccount{"operator": user}}
	authUC := usecase.NewAuthUseCase(userRepo, "jwt_secret")

	_, err := authUC.Login(usecase.LoginInput{
		Username: "operator",
		Password: "WrongPassword",
	})

	if err == nil {
		t.Fatalf("Expected error for invalid password, got nil")
	}
}
