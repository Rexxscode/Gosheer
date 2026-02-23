package routes

import (
	"net/http"

	contracthttp "github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/contracts/route"

	"goravel/app/facades"
	"goravel/app/http/controllers"
	"goravel/app/http/middleware"
)

func Web() {
	authController := controllers.NewAuthController()
	dashboardController := controllers.NewDashboardController()
	categoryController := controllers.NewCategoryController()
	productController := controllers.NewProductController()
	transactionController := controllers.NewTransactionController()
	reportController := controllers.NewReportController()

	facades.Route().Middleware(middleware.StartSession()).Group(func(router route.Router) {
		router.Get("/", func(ctx contracthttp.Context) contracthttp.Response {
			if facades.Auth(ctx).Check() {
				return ctx.Response().Redirect(http.StatusFound, "/dashboard")
			}

			return ctx.Response().Redirect(http.StatusFound, "/login")
		})

		router.Middleware(middleware.Guest()).Group(func(guest route.Router) {
			guest.Get("/login", authController.ShowLogin)
			guest.Post("/login", authController.Login)
		})

		router.Middleware(middleware.Auth()).Group(func(authed route.Router) {
			authed.Post("/logout", authController.Logout)

			authed.Get("/dashboard", dashboardController.Index)

			authed.Get("/categories", categoryController.Index)
			authed.Get("/categories/{id}", categoryController.Show)
			authed.Post("/categories", categoryController.Store)
			authed.Post("/categories/{id}/update", categoryController.Update)
			authed.Post("/categories/{id}/delete", categoryController.Destroy)

			authed.Get("/products", productController.Index)
			authed.Get("/products/create", productController.Create)
			authed.Get("/products/{id}", productController.Show)
			authed.Post("/products", productController.Store)
			authed.Get("/products/{id}/edit", productController.Edit)
			authed.Post("/products/{id}/update", productController.Update)
			authed.Post("/products/{id}/delete", productController.Destroy)

			authed.Get("/transactions", transactionController.Index)
			authed.Get("/transactions/create", transactionController.Create)
			authed.Post("/transactions/cart/add", transactionController.AddToCart)
			authed.Post("/transactions/cart/update", transactionController.UpdateCart)
			authed.Post("/transactions/cart/remove", transactionController.RemoveFromCart)
			authed.Post("/transactions/cart/clear", transactionController.ClearCart)
			authed.Post("/transactions", transactionController.Store)
			authed.Get("/transactions/{id}", transactionController.Show)

			authed.Get("/reports", reportController.Index)
		})
	})

	facades.Route().Static("public", "./public")
}
