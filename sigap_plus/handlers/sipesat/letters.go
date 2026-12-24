package sipesat

import (
	"strconv"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/services"
)

func LettersIndex(r *web.Request) *web.Response {
	q := r.URL.Query()
	search := q.Get("search")
	route := q.Get("route")
	status := q.Get("status")
	sifat := q.Get("sifat")
	page, _ := strconv.Atoi(q.Get("page"))
	if page < 1 {
		page = 1
	}
	perPage := 15

	rows, total, err := services.SearchProcessedLetters(r, search, route, status, sifat, page, perPage)
	var dbErr string
	if err != nil {
		dbErr = err.Error()
	}

	totalPages := (total + perPage - 1) / perPage
	if totalPages < 1 {
		totalPages = 1
	}

	return inertia.Render("Sipesat/Letters", inertia.Props{
		"letters": rows,
		"pagination": map[string]any{
			"page":       page,
			"perPage":    perPage,
			"total":      total,
			"totalPages": totalPages,
		},
		"filters": map[string]string{
			"search": search,
			"route":  route,
			"status": status,
			"sifat":  sifat,
		},
		"dbError": dbErr,
	})
}
