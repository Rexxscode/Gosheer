package controllers

import (
	nethttp "net/http"
	"strings"

	contracthttp "github.com/goravel/framework/contracts/http"

	"goravel/app/facades"
	websupport "goravel/app/http/support"
	"goravel/app/models"
)

type AuthController struct{}

func NewAuthController() *AuthController {
	return &AuthController{}
}

func (r *AuthController) Index(ctx contracthttp.Context) contracthttp.Response {
	return r.ShowLogin(ctx)
}

func (r *AuthController) ShowLogin(ctx contracthttp.Context) contracthttp.Response {
	data := websupport.BuildViewData(ctx, "Login")
	data["BodyTemplate"] = "auth_login_body"
	return ctx.Response().View().Make("auth_login.tmpl", data)
}

func (r *AuthController) Login(ctx contracthttp.Context) contracthttp.Response {
	validator, err := ctx.Request().Validate(map[string]string{
		"email":    "required|email",
		"password": "required|min:5",
	})
	if err != nil {
		websupport.FlashError(ctx, "Gagal memvalidasi request login.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/login")
	}

	if validator.Fails() {
		websupport.FlashValidationErrors(ctx, validator.Errors())
		websupport.FlashOldInput(ctx, ctx.Request().All())
		return ctx.Response().Redirect(nethttp.StatusFound, "/login")
	}

	email := strings.TrimSpace(ctx.Request().Input("email"))
	password := ctx.Request().Input("password")

	var user models.User
	if err := facades.Orm().Query().Where("email", email).First(&user); err != nil {
		websupport.FlashError(ctx, "Email atau password tidak valid.")
		websupport.FlashOldInput(ctx, map[string]any{"email": email})
		return ctx.Response().Redirect(nethttp.StatusFound, "/login")
	}

	if !facades.Hash().Check(password, user.Password) {
		websupport.FlashError(ctx, "Email atau password tidak valid.")
		websupport.FlashOldInput(ctx, map[string]any{"email": email})
		return ctx.Response().Redirect(nethttp.StatusFound, "/login")
	}

	if _, err := facades.Auth(ctx).Login(&user); err != nil {
		websupport.FlashError(ctx, "Login gagal, silakan coba lagi.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/login")
	}

	websupport.FlashSuccess(ctx, "Login berhasil. Selamat datang di Gosheer.")
	return ctx.Response().Redirect(nethttp.StatusFound, "/dashboard")
}

func (r *AuthController) Logout(ctx contracthttp.Context) contracthttp.Response {
	if err := facades.Auth(ctx).Logout(); err != nil {
		websupport.FlashError(ctx, "Logout gagal.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/dashboard")
	}

	websupport.FlashSuccess(ctx, "Anda berhasil logout.")
	return ctx.Response().Redirect(nethttp.StatusFound, "/login")
}
