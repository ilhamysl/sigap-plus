package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/listeners"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Users: []laravel.UserProvider{
			laravel.Users[models.User](models.Users{}),
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// Percayai reverse proxy lokal (Caddy di host VPS) agar X-Forwarded-Proto HTTPS dikenali.
			m.Proxies = []string{"127.0.0.1", "::1", "172.16.0.0/12", "10.0.0.0/8"}
			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(inertia.Middleware{
				Share:          share,
				ErrorPage:      "Error",
				EncryptHistory: true,
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	u := models.CurrentUser(r)
	var authUser any
	if u != nil {
		authUser = map[string]any{
			"id":        u.ID,
			"name":      u.Name,
			"email":     u.Email,
			"role":      u.Role,
			"is_active": u.IsActive,
		}
	}
	sipesatURL := "https://sipesat.jagoanlupa.xyz"
	if svc := services.From(r); svc != nil && svc.Sipesat != nil && svc.Sipesat.PublicURL != "" {
		sipesatURL = svc.Sipesat.PublicURL
	}
	return inertia.Props{
		"name":             config.From(r).App.Name,
		"status":           r.Session().Get("status"),
		"auth":             map[string]any{"user": authUser},
		"sipesatPublicUrl": sipesatURL,
		"currentPath":      r.URL.Path,
	}, nil
}
