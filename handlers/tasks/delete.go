package tasks

import (
	"app/models"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

func Delete(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "id")
	if err != nil{
		return web.Fail(err)
	}

	if err:= model.Delete(r, &task);err != nil{
			return web.Fail(err)
	}

	return web.JSON(map[string]any{"deleted": true})
}
