package middleware

import (
	contracthttp "github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/session"
	"github.com/goravel/framework/support/carbon"
	"github.com/goravel/framework/support/color"
)

// StartSession ensures every web request has an initialized session.
func StartSession() contracthttp.Middleware {
	return func(ctx contracthttp.Context) {
		req := ctx.Request()

		if req.HasSession() || session.ConfigFacade.GetString("session.default") == "" {
			req.Next()
			return
		}

		driver, err := session.SessionFacade.Driver()
		if err != nil {
			color.Errorln(err)
			req.Next()
			return
		}

		s, err := session.SessionFacade.BuildSession(driver)
		if err != nil {
			color.Errorln(err)
			req.Next()
			return
		}

		s.SetID(req.Cookie(s.GetName()))
		s.Start()
		req.SetSession(s)

		config := session.ConfigFacade
		ctx.Response().Cookie(contracthttp.Cookie{
			Name:     s.GetName(),
			Value:    s.GetID(),
			Expires:  carbon.Now().AddMinutes(config.GetInt("session.lifetime", 120)).StdTime(),
			Path:     config.GetString("session.path"),
			Domain:   config.GetString("session.domain"),
			Secure:   config.GetBool("session.secure"),
			HttpOnly: config.GetBool("session.http_only"),
			SameSite: config.GetString("session.same_site"),
		})

		req.Next()

		if err = s.Save(); err != nil {
			color.Errorf("Error saving session: %s\n", err)
		}

		session.SessionFacade.ReleaseSession(s)
	}
}
