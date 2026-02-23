package support

import (
	"fmt"
	"time"

	contracthttp "github.com/goravel/framework/contracts/http"
	contractvalidation "github.com/goravel/framework/contracts/validation"
	"github.com/spf13/cast"

	"goravel/app/facades"
	"goravel/app/models"
)

func BuildViewData(ctx contracthttp.Context, title string) map[string]any {
	data := map[string]any{
		"AppName":       "Gosheer",
		"Title":         title,
		"Path":          ctx.Request().Path(),
		"Authenticated": false,
		"Errors":        map[string]string{},
		"Old":           map[string]any{},
		"Year":          time.Now().Year(),
	}

	session := ctx.Request().Session()
	if session != nil {
		data["FlashSuccess"] = cast.ToString(session.Get("flash_success", ""))
		data["FlashError"] = cast.ToString(session.Get("flash_error", ""))
		data["Errors"] = toStringMap(session.Get("errors", map[string]string{}))
		data["Old"] = toAnyMap(session.Get("old", map[string]any{}))
	}

	if facades.Auth(ctx).Check() {
		var user models.User
		if err := facades.Auth(ctx).User(&user); err == nil {
			data["Authenticated"] = true
			data["CurrentUser"] = user
		}
	}

	return data
}

func MergeViewData(base map[string]any, extra map[string]any) map[string]any {
	for key, value := range extra {
		base[key] = value
	}

	return base
}

func FlashSuccess(ctx contracthttp.Context, message string) {
	if session := ctx.Request().Session(); session != nil {
		session.Flash("flash_success", message)
	}
}

func FlashError(ctx contracthttp.Context, message string) {
	if session := ctx.Request().Session(); session != nil {
		session.Flash("flash_error", message)
	}
}

func FlashOldInput(ctx contracthttp.Context, input map[string]any) {
	if session := ctx.Request().Session(); session != nil {
		old := map[string]any{}
		for key, value := range input {
			if key == "password" || key == "password_confirmation" {
				continue
			}
			old[key] = value
		}
		session.Flash("old", old)
	}
}

func FlashValidationErrors(ctx contracthttp.Context, errors contractvalidation.Errors) {
	if session := ctx.Request().Session(); session != nil {
		session.Flash("errors", FlattenValidationErrors(errors))
	}
}

func FlattenValidationErrors(errors contractvalidation.Errors) map[string]string {
	result := map[string]string{}
	if errors == nil {
		return result
	}

	for field, fieldErrors := range errors.All() {
		for _, message := range fieldErrors {
			result[field] = message
			break
		}
	}

	return result
}

func toStringMap(value any) map[string]string {
	result := map[string]string{}

	switch typed := value.(type) {
	case map[string]string:
		return typed
	case map[string]any:
		for key, raw := range typed {
			result[key] = cast.ToString(raw)
		}
	case map[any]any:
		for key, raw := range typed {
			result[fmt.Sprint(key)] = cast.ToString(raw)
		}
	}

	return result
}

func toAnyMap(value any) map[string]any {
	result := map[string]any{}

	switch typed := value.(type) {
	case map[string]any:
		return typed
	case map[string]string:
		for key, raw := range typed {
			result[key] = raw
		}
	case map[any]any:
		for key, raw := range typed {
			result[fmt.Sprint(key)] = raw
		}
	}

	return result
}
