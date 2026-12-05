package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	authhandlers "app/handlers/auth"
	"app/handlers/maildemo"
	"app/handlers/tasks"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/login", authhandlers.Login).Name("login")
	route.Post("/login", authhandlers.Store)
	route.Get("/register", authhandlers.Register)
	route.Post("/register", authhandlers.Create)
	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/", tasks.Index).Name("dashboard")
		route.Post("/tasks", tasks.Store)
		route.Patch("/tasks/{task}/toggle", tasks.Toggle)
		route.Delete("/tasks/{task}", tasks.Destroy)
		route.Get("/mail", maildemo.Show)
		route.Post("/mail", maildemo.Send)
		route.Post("/logout", authhandlers.Destroy)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
