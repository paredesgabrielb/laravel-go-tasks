package 2026-12-12T20:18:45


type CreateTaskRequest struct{
	Title string `json:"title" validate:"required,min=3,max=150"` 
}

type UpdateTaskRequest struct{
	Title *string `json:"title" validate:"omitempty,min=3,max=150"`
	Completed *bool `json:"completed"`
}
