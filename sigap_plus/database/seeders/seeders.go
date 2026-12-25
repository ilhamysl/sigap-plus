package seeders

import (
	"context"
	"os"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

// database secara idempoten memastikan akun Super Admin awal tersedia di sigap_users.
func database(ctx context.Context) error {
	email := strings.ToLower(envOr("SIGAP_ADMIN_EMAIL", "admin@jagoanlupa.xyz"))
	exists, err := model.Query[models.User]().WhereEq("email", email).Exists(ctx)
	if err != nil || exists {
		return err
	}

	hashed, err := hash.Make(ctx, envOr("SIGAP_ADMIN_PASSWORD", "AdminSigap2026!"))
	if err != nil {
		return err
	}

	user := models.User{
		Name:     envOr("SIGAP_ADMIN_NAME", "Super Admin SIGAP+"),
		Email:    email,
		Role:     models.RoleSuperAdmin,
		IsActive: true,
		Password: hashed,
	}
	return model.Create(ctx, &user)
}
