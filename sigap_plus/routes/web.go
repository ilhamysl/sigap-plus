package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/dashboard"
	"app/handlers/sessions"
	"app/handlers/sipesat"
	"app/handlers/users"
	"app/middleware"
	"app/models"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", func(r *web.Request) *web.Response {
		if auth.Check(r) {
			return web.RedirectRoute("dashboard")
		}
		return web.RedirectRoute("login")
	}).Name("home")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")
		route.Get("/dashboard", dashboard.Show).Name("dashboard")

		// Modul SIPESAT — operasional harian (super_admin, admin, operator)
		route.Get("/sipesat/letters", sipesat.LettersIndex).Name("sipesat.letters")

		route.Get("/sipesat/employees", sipesat.EmployeesIndex).Name("sipesat.employees")
		route.Post("/sipesat/employees", sipesat.EmployeesStore)
		route.Put("/sipesat/employees/{id}", sipesat.EmployeesUpdate).Where("id", routing.Number)
		route.Delete("/sipesat/employees/{id}", sipesat.EmployeesDestroy).Where("id", routing.Number)

		route.Get("/sipesat/connections", sipesat.ConnectionsShow).Name("sipesat.connections")
		route.Get("/sipesat/connections/status", sipesat.ConnectionsLiveStatus)
		route.Post("/sipesat/wa/connect", sipesat.WAConnect)
		route.Post("/sipesat/wa/pair", sipesat.WAPair)
		route.Post("/sipesat/srikandi/connect", sipesat.SrikandiConnect)
		route.Post("/sipesat/srikandi/check", sipesat.SrikandiCheck)

		// Pengaturan kritis SIPESAT & Manajemen Akun (hanya admin & super_admin)
		route.Middleware(middleware.RequireRole(models.RoleSuperAdmin, models.RoleAdmin)).Group(func(route *routing.Router) {
			route.Get("/sipesat/settings", sipesat.SettingsShow).Name("sipesat.settings")
			route.Post("/sipesat/settings", sipesat.SettingsUpdate)
			route.Get("/sipesat/wa/groups", sipesat.WAGroups)
			route.Post("/sipesat/wa/logout", sipesat.WALogout)
			route.Post("/sipesat/srikandi/disconnect", sipesat.SrikandiDisconnect)

			route.Get("/users", users.Index).Name("users.index")
			route.Post("/users", users.Store)
			route.Put("/users/{id}", users.Update).Where("id", routing.Number)
			route.Delete("/users/{id}", users.Destroy).Where("id", routing.Number)
		})

		// Audit Log Sistem (khusus super_admin)
		route.Middleware(middleware.RequireRole(models.RoleSuperAdmin)).Group(func(route *routing.Router) {
			route.Get("/audit-logs", users.AuditIndex).Name("audit.index")
		})
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
