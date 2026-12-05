package maildemo

import (
	"go.laravel.com/inertia"
	"go.laravel.com/mail"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	return inertia.Render("Mail/Index", inertia.Props{"user": models.CurrentUser(r)})
}

func Send(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	err := mail.To(user).Send(r, mail.Message{Subject: "Laravel Go mail demo", Text: "Your Laravel Go mail setup is working."})
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "status", "Email sent through the configured mailer.")
	return web.Redirect("/mail")
}
