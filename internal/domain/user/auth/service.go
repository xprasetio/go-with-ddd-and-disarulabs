package auth

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/redis/go-redis/v9"
)

type Service interface {
	GenerateTokens(ctx context.Context, userID int, role string) (accessToken, refreshToken string, err error)
	ValidateAccessToken(ctx context.Context, tokenString string) (*jwt.Token, error)
	Logout(ctx context.Context, userID int) error
}

type authService struct {
	secretKey     string
	redisClient   *redis.Client
	tokenDuration time.Duration
	refreshTTL    time.Duration
}

func NewAuthService(cfg interface{ GetJwtSecret() string }, rdb *redis.Client) Service {
	return &authService{
		secretKey:     cfg.GetJwtSecret(),
		redisClient:   rdb,
		tokenDuration: 24 * time.Hour,
		refreshTTL:    7 * 24 * time.Hour,
	}
}

func (s *authService) GenerateTokens(ctx context.Context, userID int, role string) (string, string, error) {
	accessToken, err := s.generateToken(userID, role, s.tokenDuration)
	if err != nil {
		return "", "", err
	}
	refreshToken, err := s.generateToken(userID, role, s.refreshTTL)
	if err != nil {
		return "", "", err
	}
	if err := s.redisClient.Set(ctx, refreshTokenKey(userID), refreshToken, s.refreshTTL).Err(); err != nil {
		return "", "", err
	}
	return accessToken, refreshToken, nil
}

func (s *authService) generateToken(userID int, role string, duration time.Duration) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"role":    role,
		"exp":     time.Now().Add(duration).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.secretKey))
}

func (s *authService) ValidateAccessToken(ctx context.Context, tokenString string) (*jwt.Token, error) {
	return jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return []byte(s.secretKey), nil
	})
}

func (s *authService) Logout(ctx context.Context, userID int) error {
	return s.redisClient.Del(ctx, refreshTokenKey(userID)).Err()
}

func refreshTokenKey(userID int) string {
	return "refresh_token:" + strconv.Itoa(userID)
}
