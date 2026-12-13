package tasks

import (
	"app/models"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "id")
	if err != nil{
			return web.Fail(err)
	}
	return web.JSON(task)
}

