package tasks

import "go.laravel.com/web"

func Page(r *web.Request) *web.Response {
	return web.View("tasks.index", nil)
}
