package middleware

import (
	nethttp "net/http"

	contracthttp "github.com/goravel/framework/contracts/http"

	"goravel/app/facades"
)

func Auth() contracthttp.Middleware {
	return func(ctx contracthttp.Context) {
		if facades.Auth(ctx).Guest() {
			if session := ctx.Request().Session(); session != nil {
				session.Flash("flash_error", "Silakan login terlebih dahulu.")
			}
			_ = ctx.Response().Redirect(nethttp.StatusFound, "/login").Abort()
			return
		}

		ctx.Request().Next()
	}
}
