package authhandlers

import (
	"go.laravel.com/auth"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Credentials struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *Credentials) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required, rule.Email), rule.Field(&f.Password, rule.Required))
}

type Registration struct {
	Name                 string `json:"name"`
	Email                string `json:"email" transform:"lowercase"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

func (f *Registration) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

func Login(r *web.Request) *web.Response    { return inertia.Render("Auth/Login", inertia.Props{}) }
func Register(r *web.Request) *web.Response { return inertia.Render("Auth/Register", inertia.Props{}) }
func Store(r *web.Request) *web.Response {
	f, err := r.Validate[Credentials]()
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Attempt(r, f.Email, f.Password, false); err != nil {
		return web.Fail(err)
	}
	return auth.RedirectIntendedRoute("dashboard")
}
func Create(r *web.Request) *web.Response {
	f, err := r.Validate[Registration]()
	if err != nil {
		return web.Fail(err)
	}
	password, err := hash.Make(r, f.Password)
	if err != nil {
		return web.Fail(err)
	}
	u := models.User{Name: f.Name, Email: f.Email, Password: password}
	if err := model.Create(r, &u); err != nil {
		return web.Fail(err)
	}
	if err := auth.Login(r, &u, false); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/")
}
func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	inertia.ClearHistory(r)
	return web.Redirect("/")
}
