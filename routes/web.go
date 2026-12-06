package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/accounts"
	"app/handlers/registrations"
	"app/handlers/sessions"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/", accounts.Index).Name("home")
		route.Get("/accounts", accounts.Index).Name("accounts.index")
		route.Post("/accounts", accounts.Store).Name("accounts.store")
		route.Post("/deposit", accounts.Deposit).Name("accounts.deposit")
		route.Post("/withdraw", accounts.Withdraw).Name("accounts.withdraw")
		route.Post("/transfer", accounts.Transfer).Name("accounts.transfer")
		route.Post("/logout", sessions.Destroy).Name("logout")
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
