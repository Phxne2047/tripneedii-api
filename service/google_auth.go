package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"unicode/utf8"

	"google.golang.org/api/idtoken"
	"gorm.io/gorm"

	"tripneedii-api-backend/model/entity"
	"tripneedii-api-backend/repository"
)

var (
	ErrInvalidGoogleToken = errors.New("invalid Google ID token")
	ErrUnverifiedEmail    = errors.New("Google account email is not verified")
)

type googleAuthService struct{}

type GoogleAuthService interface {
	LoginOrRegister(ctx context.Context, token string) (*entity.User, error)
}

func NewGoogleAuthService() GoogleAuthService {
	return &googleAuthService{}
}

func ValidateGoogleAuthConfig() error {
	_, err := loadGoogleAuthConfig()
	return err
}

func (s *googleAuthService) LoginOrRegister(ctx context.Context, token string) (*entity.User, error) {
	googleClientID, err := loadGoogleAuthConfig()
	if err != nil {
		return nil, err
	}

	payload, err := idtoken.Validate(ctx, token, googleClientID)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidGoogleToken, err)
	}

	email, _ := payload.Claims["email"].(string)
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" {
		return nil, ErrInvalidGoogleToken
	}
	emailVerified, _ := payload.Claims["email_verified"].(bool)
	if !emailVerified {
		return nil, ErrUnverifiedEmail
	}

	userRepo := repository.NewUserRepository()
	user, err := userRepo.FindUserByEmail(ctx, email)
	if err == nil {
		return user, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("find user by email: %w", err)
	}

	user, err = registerUser(ctx, userRepo, payload, email)
	if err != nil {
		return nil, fmt.Errorf("register user: %w", err)
	}
	return user, nil
}

func loadGoogleAuthConfig() (string, error) {
	googleClientID := strings.TrimSpace(os.Getenv("GOOGLE_CLIENT_ID"))
	if googleClientID == "" {
		return "", errors.New("GOOGLE_CLIENT_ID is required")
	}

	return googleClientID, nil
}

func registerUser(
	ctx context.Context,
	userRepo repository.UserRepository,
	payload *idtoken.Payload,
	email string,
) (*entity.User, error) {
	travelStyleID, err := userRepo.GetDefaultTravelStyleID(ctx)
	if err != nil {
		return nil, fmt.Errorf("get default travel style: %w", err)
	}

	fullName, _ := payload.Claims["name"].(string)
	fullName = strings.TrimSpace(fullName)
	if fullName == "" {
		fullName = strings.SplitN(email, "@", 2)[0]
	}
	fullName = truncateRunes(fullName, 255)

	aliasName := truncateRunes(fullName, 100)
	var avatarURL *string
	if picture, _ := payload.Claims["picture"].(string); picture != "" {
		avatarURL = &picture
	}

	user := &entity.User{
		Email:          email,
		TravelStyleID:  travelStyleID,
		FullName:       fullName,
		AliasName:      aliasName,
		AvatarURL:      avatarURL,
		FoodPref:       "",
		ShoppingPref:   "",
		LodgingPref:    "",
		TransportPref:  "",
		AttractionPref: "",
	}
	if err := userRepo.CreateUser(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func truncateRunes(value string, maxRunes int) string {
	if utf8.RuneCountInString(value) <= maxRunes {
		return value
	}
	runes := []rune(value)
	return string(runes[:maxRunes])
}
