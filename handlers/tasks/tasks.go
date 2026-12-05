package tasks

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type NewTask struct {
	Title string `json:"title"`
}

func (f *NewTask) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Title, rule.Required, rule.Max(255)))
}

func Index(r *web.Request) *web.Response {
	tasks, err := model.Query[models.Task]().Latest("created_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Tasks/Index", inertia.Props{"tasks": tasks})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewTask]()
	if err != nil {
		return web.Fail(err)
	}
	task := models.Task{Title: form.Title}
	if err := model.Create(r, &task); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/")
}

func Toggle(r *web.Request) *web.Response {
	id, err := r.PathInt("task")
	if err != nil {
		return web.Fail(err)
	}
	task, err := model.Query[models.Task]().Find(r, id)
	if err != nil {
		return web.Fail(err)
	}
	task.Done = !task.Done
	if err := model.Save(r, &task); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/")
}
func Destroy(r *web.Request) *web.Response {
	id, err := r.PathInt("task")
	if err != nil {
		return web.Fail(err)
	}
	task, err := model.Query[models.Task]().Find(r, id)
	if err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, &task); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/")
}
