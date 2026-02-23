package middleware

import (
	nethttp "net/http"

	contracthttp "github.com/goravel/framework/contracts/http"

	"goravel/app/facades"
)

func Guest() contracthttp.Middleware {
	return func(ctx contracthttp.Context) {
		if facades.Auth(ctx).Check() {
			_ = ctx.Response().Redirect(nethttp.StatusFound, "/dashboard").Abort()
			return
		}

		ctx.Request().Next()
	}
}
