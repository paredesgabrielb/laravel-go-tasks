package tasks

import (
	"app/models"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

func Index(r *web.Request) *web.Response {
	tasks, err := model.Query[models.Task]().
											Latest("created_at").
											Get(r)
	if err != nil{
			return web.Fail(err)
	}

	return web.JSON(tasks)
}
