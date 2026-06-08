package repository

import (
	"context"
	"database/sql"
	"go-boilerplate/internal/domain/user"
)

type userRepo struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) user.Repository {
	return &userRepo{db: db}
}

func (r *userRepo) Create(ctx context.Context, u *user.User) error {
	query := `INSERT INTO users (name, email, password, role, email_verified, provider, provider_id, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, NULLIF($7, ''), $8, $9) RETURNING id`

	return r.db.QueryRowContext(
		ctx,
		query,
		u.Name,
		u.Email,
		u.Password,
		u.Role,
		u.EmailVerified,
		u.Provider,
		u.ProviderID,
		u.CreatedAt,
		u.UpdatedAt,
	).Scan(&u.ID)
}

func (r *userRepo) FindByEmail(ctx context.Context, email string) (*user.User, error) {
	query := `SELECT id, name, email, COALESCE(password, ''), role, email_verified, email_verified_at,
		provider, COALESCE(provider_id, ''), created_at, updated_at FROM users WHERE email = $1`

	u := &user.User{}
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&u.ID,
		&u.Name,
		&u.Email,
		&u.Password,
		&u.Role,
		&u.EmailVerified,
		&u.EmailVerifiedAt,
		&u.Provider,
		&u.ProviderID,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return u, err
}

func (r *userRepo) FindByID(ctx context.Context, id int) (*user.User, error) {
	query := `SELECT id, name, email, COALESCE(password, ''), role, email_verified, email_verified_at,
		provider, COALESCE(provider_id, ''), created_at, updated_at FROM users WHERE id = $1`

	u := &user.User{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&u.ID,
		&u.Name,
		&u.Email,
		&u.Password,
		&u.Role,
		&u.EmailVerified,
		&u.EmailVerifiedAt,
		&u.Provider,
		&u.ProviderID,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return u, err
}

func (r *userRepo) Update(ctx context.Context, u *user.User) error {
	query := `UPDATE users SET name = $1, email = $2, password = $3, role = $4, email_verified = $5,
		email_verified_at = $6, provider = $7, provider_id = NULLIF($8, ''), updated_at = $9 WHERE id = $10`
	_, err := r.db.ExecContext(
		ctx,
		query,
		u.Name,
		u.Email,
		u.Password,
		u.Role,
		u.EmailVerified,
		u.EmailVerifiedAt,
		u.Provider,
		u.ProviderID,
		u.UpdatedAt,
		u.ID,
	)
	return err
}

func (r *userRepo) CreateEmailVerification(ctx context.Context, ev *user.EmailVerification) error {
	query := `INSERT INTO email_verifications (user_id, code, expired_at, verified, created_at)
		VALUES ($1, $2, $3, $4, $5) RETURNING id`
	return r.db.QueryRowContext(ctx, query, ev.UserID, ev.Code, ev.ExpiredAt, ev.Verified, ev.CreatedAt).Scan(&ev.ID)
}

func (r *userRepo) FindEmailVerificationCode(ctx context.Context, userID int, code string) (*user.EmailVerification, error) {
	query := `SELECT id, user_id, code, expired_at, verified, created_at FROM email_verifications
		WHERE user_id = $1 AND code = $2 ORDER BY created_at DESC LIMIT 1`
	ev := &user.EmailVerification{}
	err := r.db.QueryRowContext(ctx, query, userID, code).Scan(&ev.ID, &ev.UserID, &ev.Code, &ev.ExpiredAt, &ev.Verified, &ev.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return ev, err
}

func (r *userRepo) MarkEmailVerificationAsVerified(ctx context.Context, id int) error {
	_, err := r.db.ExecContext(ctx, `UPDATE email_verifications SET verified = true WHERE id = $1`, id)
	return err
}

func (r *userRepo) DeleteEmailVerificationsByUserID(ctx context.Context, userID int) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM email_verifications WHERE user_id = $1`, userID)
	return err
}
