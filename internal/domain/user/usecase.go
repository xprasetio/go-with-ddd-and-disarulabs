package user

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"go-boilerplate/internal/domain/user/auth"
	"math/big"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type Usecase interface {
	Register(ctx context.Context, req RegisterRequest) (*User, error)
	Login(ctx context.Context, req LoginRequest) (*LoginResponse, error)
	VerifyEmail(ctx context.Context, req VerifyEmailRequest) (*LoginResponse, error)
	GetProfile(ctx context.Context, userID int) (*User, error)
	Logout(ctx context.Context, userID int) error
}

type userUsecase struct {
	repo        Repository
	authService auth.Service
	mailer      Mailer
	otpStore    OTPStore
}

func NewUserUsecase(repo Repository, authService auth.Service, mailer Mailer, otpStore OTPStore) Usecase {
	return &userUsecase{repo: repo, authService: authService, mailer: mailer, otpStore: otpStore}
}

func (u *userUsecase) Register(ctx context.Context, req RegisterRequest) (*User, error) {
	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	if req.Name == "" {
		return nil, errors.New("name is required")
	}
	if req.Email == "" || !strings.Contains(req.Email, "@") {
		return nil, errors.New("valid email is required")
	}
	if len(req.Password) < 6 {
		return nil, errors.New("password must be at least 6 characters")
	}

	existing, err := u.repo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("email already exists")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	newUser := &User{
		Name:          req.Name,
		Email:         req.Email,
		Password:      string(hashedPassword),
		Role:          "user",
		EmailVerified: false,
		Provider:      "local",
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := u.repo.Create(ctx, newUser); err != nil {
		return nil, err
	}

	code, err := generateOTPCode(6)
	if err != nil {
		return nil, err
	}

	if err := u.otpStore.Save(ctx, newUser.Email, code, 10*time.Minute); err != nil {
		return nil, err
	}

	if u.mailer != nil {
		if err := u.mailer.SendVerificationCode(ctx, newUser.Email, newUser.Name, code); err != nil {
			return nil, err
		}
	}

	return newUser, nil
}

func (u *userUsecase) Login(ctx context.Context, req LoginRequest) (*LoginResponse, error) {
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))

	user, err := u.repo.FindByEmail(ctx, req.Email)
	if err != nil || user == nil {
		return nil, errors.New("invalid email or password")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	accessToken, refreshToken, err := u.authService.GenerateTokens(ctx, user.ID, user.Role)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		User:         *user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (u *userUsecase) VerifyEmail(ctx context.Context, req VerifyEmailRequest) (*LoginResponse, error) {
	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	req.Code = strings.TrimSpace(req.Code)

	if req.Email == "" || !strings.Contains(req.Email, "@") {
		return nil, errors.New("valid email is required")
	}
	if req.Code == "" {
		return nil, errors.New("verification code is required")
	}

	verifiedUser, err := u.repo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if verifiedUser == nil {
		return nil, errors.New("invalid verification code")
	}

	if !verifiedUser.EmailVerified {
		storedCode, err := u.otpStore.Get(ctx, verifiedUser.Email)
		if err != nil {
			return nil, err
		}
		if storedCode == "" {
			return nil, errors.New("verification code has expired")
		}
		if storedCode != req.Code {
			return nil, errors.New("invalid verification code")
		}

		now := time.Now()
		verifiedUser.EmailVerified = true
		verifiedUser.EmailVerifiedAt = &now
		verifiedUser.UpdatedAt = now

		if err := u.repo.Update(ctx, verifiedUser); err != nil {
			return nil, err
		}
		if err := u.otpStore.Delete(ctx, verifiedUser.Email); err != nil {
			return nil, err
		}
	}

	accessToken, refreshToken, err := u.authService.GenerateTokens(ctx, verifiedUser.ID, verifiedUser.Role)
	if err != nil {
		return nil, err
	}

	return &LoginResponse{
		User:         *verifiedUser,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (u *userUsecase) GetProfile(ctx context.Context, userID int) (*User, error) {
	if userID <= 0 {
		return nil, errors.New("invalid user")
	}

	profile, err := u.repo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if profile == nil {
		return nil, errors.New("user not found")
	}

	return profile, nil
}

func (u *userUsecase) Logout(ctx context.Context, userID int) error {
	if userID <= 0 {
		return errors.New("invalid user")
	}
	return u.authService.Logout(ctx, userID)
}

func generateOTPCode(length int) (string, error) {
	code := ""
	for i := 0; i < length; i++ {
		digit, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", err
		}
		code += fmt.Sprintf("%d", digit.Int64())
	}
	return code, nil
}
