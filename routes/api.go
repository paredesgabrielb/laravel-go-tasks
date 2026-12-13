package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
	"app/handlers/tasks"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
	route.Get("/tasks",tasks.Index)
	route.Get("/tasks/{id}",tasks.Show)
	route.Post("/tasks",tasks.Store)
	route.Put("/tasks/{id}",tasks.Update)
	route.Patch("/tasks/{id}",tasks.Update)
	route.Delete("/tasks/{id}",tasks.Delete)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
