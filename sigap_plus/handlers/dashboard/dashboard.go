package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
)

func Show(r *web.Request) *web.Response {
	svc := services.From(r)
	stats := services.ReadDashboardStats(r)
	recent, _, _ := services.SearchProcessedLetters(r, "", "all", "all", "all", 1, 8)

	var sipesatState map[string]any
	var sipesatErr string
	if st, err := svc.Sipesat.State(r); err != nil {
		sipesatErr = err.Error()
	} else {
		sipesatState = st
	}

	return inertia.Render("Dashboard", inertia.Props{
		"stats":         stats,
		"recentLetters": recent,
		"sipesatState":  sipesatState,
		"sipesatError":  sipesatErr,
	})
}
