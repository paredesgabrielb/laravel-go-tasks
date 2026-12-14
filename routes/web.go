package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/tasks"
)

func Web(route *routing.Router, cfg *config.Config) {
	// route.Get("/", welcome.Show)

	route.Get("/", tasks.Page).Name("tasks.page")
	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
