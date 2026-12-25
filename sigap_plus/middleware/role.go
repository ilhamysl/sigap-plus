package middleware

import (
	"net/http"

	"go.laravel.com/web"

	"app/models"
)

// RequireRole memastikan pengguna yang sedang login memiliki salah satu role yang diizinkan.
func RequireRole(roles ...string) web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		u := models.CurrentUser(r)
		if u == nil || !u.HasRole(roles...) {
			return web.Abort(http.StatusForbidden)
		}
		return next(r)
	})
}
