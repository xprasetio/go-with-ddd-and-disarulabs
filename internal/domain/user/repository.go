package user

import "context"

type Repository interface {
	Create(ctx context.Context, user *User) error
	FindByEmail(ctx context.Context, email string) (*User, error)
	FindByID(ctx context.Context, id int) (*User, error)
	Update(ctx context.Context, user *User) error

	CreateEmailVerification(ctx context.Context, ev *EmailVerification) error
	FindEmailVerificationCode(ctx context.Context, userID int, code string) (*EmailVerification, error)
	MarkEmailVerificationAsVerified(ctx context.Context, id int) error
	DeleteEmailVerificationsByUserID(ctx context.Context, userID int) error
}
