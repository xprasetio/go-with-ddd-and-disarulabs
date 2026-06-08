package user

import "context"

type Mailer interface {
	SendVerificationCode(ctx context.Context, toEmail, toName, code string) error
}
