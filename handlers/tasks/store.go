package tasks

import (
	"app/dto"
	"app/models"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response {
	input, err := r.Validate[dto.CreateTaskRequest]()
	if err != nil{
		return web.Fail(err)
	}

	task := models.Task{
		Title: input.Title,
		Completed: false,
	}

	if err:= model.Create(r, &task);err != nil{
			return web.Fail(err)
	}

	return web.JSON(task)
}
