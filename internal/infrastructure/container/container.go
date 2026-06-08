package container

import (
	"database/sql"
	"go-boilerplate/config"
	"go-boilerplate/internal/domain/user"
	"go-boilerplate/internal/domain/user/auth"
	"go-boilerplate/internal/infrastructure/database"
	"go-boilerplate/internal/infrastructure/email"
	infraRedis "go-boilerplate/internal/infrastructure/redis"
	"go-boilerplate/internal/infrastructure/repository"

	"github.com/redis/go-redis/v9"
	"github.com/sarulabs/di/v2"
)

func NewContainer() di.Container {
	builder, _ := di.NewBuilder()

	// Config
	_ = builder.Add(di.Def{
		Name: "config",
		Build: func(ctn di.Container) (interface{}, error) {
			return config.LoadConfig(), nil
		},
	})

    // Google OAuth Service
    _ = builder.Add(di.Def{
        Name: "google-oauth-service",
        Build: func(ctn di.Container) (interface{}, error) {
            cfg := ctn.Get("config").(*config.Config)
            return user.NewGoogleOAuthService(
                cfg.GoogleClientID,
                cfg.GoogleClientSecret,
                cfg.GoogleRedirectURL,
            ), nil
        },
    })

	// Database
	_ = builder.Add(di.Def{
		Name: "postgres",
		Build: func(ctn di.Container) (interface{}, error) {
			cfg := ctn.Get("config").(*config.Config)
			return database.NewPostgresDB(cfg), nil
		},
		Close: func(obj interface{}) error {
			return obj.(*sql.DB).Close()
		},
	})

	// Redis
	_ = builder.Add(di.Def{
		Name: "redis",
		Build: func(ctn di.Container) (interface{}, error) {
			cfg := ctn.Get("config").(*config.Config)
			return infraRedis.NewRedisClient(cfg), nil
		},
		Close: func(obj interface{}) error {
			return obj.(*redis.Client).Close()
		},
	})

	// Auth Service
	_ = builder.Add(di.Def{
		Name: "auth-service",
		Build: func(ctn di.Container) (interface{}, error) {
			cfg := ctn.Get("config").(*config.Config)
			rdb := ctn.Get("redis").(*redis.Client)
			return auth.NewAuthService(cfg, rdb), nil
		},
	})

	// Mailer
	_ = builder.Add(di.Def{
		Name: "mailer",
		Build: func(ctn di.Container) (interface{}, error) {
			cfg := ctn.Get("config").(*config.Config)
			return email.NewSMTPMailer(cfg), nil
		},
	})

	// OTP Store
	_ = builder.Add(di.Def{
		Name: "otp-store",
		Build: func(ctn di.Container) (interface{}, error) {
			rdb := ctn.Get("redis").(*redis.Client)
			return infraRedis.NewOTPStore(rdb), nil
		},
	})

	// Repositories
	_ = builder.Add(di.Def{
		Name: "user-repo",
		Build: func(ctn di.Container) (interface{}, error) {
			db := ctn.Get("postgres").(*sql.DB)
			return repository.NewUserRepository(db), nil
		},
	})

	// Usecases
	_ = builder.Add(di.Def{
		Name: "user-usecase",
		Build: func(ctn di.Container) (interface{}, error) {
			repo := ctn.Get("user-repo").(user.Repository)
			authSvc := ctn.Get("auth-service").(auth.Service)
			mailer := ctn.Get("mailer").(user.Mailer)
			otpStore := ctn.Get("otp-store").(user.OTPStore)
			return user.NewUserUsecase(repo, authSvc, mailer, otpStore), nil
		},
	})

	return builder.Build()
}
