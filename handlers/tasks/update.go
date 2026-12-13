package tasks

import (
	"app/dto"
	"app/models"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

func Update(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "id")
	if err != nil{
		return web.Fail(err)
	}

	input, err := r.Validate[dto.UpdateTaskRequest]()
	if err != nil{
		return web.Fail(err)
	}

	if input.Title != nil{
		task.Title = *input.Title
	}
	if input.Completed != nil {
		task.Completed = *input.Completed
	}

	if err:= model.Save(r, &task);err != nil{
			return web.Fail(err)
	}

	return web.JSON(task)
}
