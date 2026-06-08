package redis

import (
	"context"
	"fmt"
	"time"

	"go-boilerplate/internal/domain/user"

	"github.com/redis/go-redis/v9"
)

type otpStore struct {
	client *redis.Client
}

func NewOTPStore(client *redis.Client) user.OTPStore {
	return &otpStore{client: client}
}

func (s *otpStore) Save(ctx context.Context, email, code string, ttl time.Duration) error {
	return s.client.Set(ctx, otpKey(email), code, ttl).Err()
}

func (s *otpStore) Get(ctx context.Context, email string) (string, error) {
	code, err := s.client.Get(ctx, otpKey(email)).Result()
	if err == redis.Nil {
		return "", nil
	}
	return code, err
}

func (s *otpStore) Delete(ctx context.Context, email string) error {
	return s.client.Del(ctx, otpKey(email)).Err()
}

func otpKey(email string) string {
	return fmt.Sprintf("email_verification:%s", email)
}
