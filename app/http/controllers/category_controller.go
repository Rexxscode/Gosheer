package controllers

import (
	"fmt"
	nethttp "net/http"
	"strings"

	contracthttp "github.com/goravel/framework/contracts/http"

	"goravel/app/facades"
	websupport "goravel/app/http/support"
	"goravel/app/models"
	appsupport "goravel/app/support"
)

type CategoryController struct{}

func NewCategoryController() *CategoryController {
	return &CategoryController{}
}

func (r *CategoryController) Index(ctx contracthttp.Context) contracthttp.Response {
	page := appsupport.NormalizePage(ctx.Request().QueryInt("page", 1))
	const perPage = 10

	var categories []models.Category
	var total int64
	err := facades.Orm().Query().Model(&models.Category{}).
		OrderByDesc("id").
		Paginate(page, perPage, &categories, &total)
	if err != nil {
		websupport.FlashError(ctx, "Gagal memuat data kategori.")
	}

	pagination := appsupport.NewPagination(page, perPage, total)

	editID := uint(ctx.Request().QueryInt("edit", 0))
	editCategory := models.Category{}
	if editID > 0 {
		_ = facades.Orm().Query().Where("id", editID).First(&editCategory)
	}

	data := websupport.BuildViewData(ctx, "Kategori Produk")
	data = websupport.MergeViewData(data, map[string]any{
		"BodyTemplate":    "categories_body",
		"Categories":      categories,
		"Pagination":      pagination,
		"EditCategory":    editCategory,
		"HasEditCategory": editCategory.ID > 0,
	})

	return ctx.Response().View().Make("categories_index.tmpl", data)
}

func (r *CategoryController) Show(ctx contracthttp.Context) contracthttp.Response {
	id := uint(ctx.Request().RouteInt64("id"))
	if id == 0 {
		websupport.FlashError(ctx, "Kategori tidak ditemukan.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/categories")
	}

	var category models.Category
	if err := facades.Orm().Query().Where("id", id).First(&category); err != nil {
		websupport.FlashError(ctx, "Kategori tidak ditemukan.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/categories")
	}

	data := websupport.BuildViewData(ctx, "Detail Kategori")
	data = websupport.MergeViewData(data, map[string]any{
		"BodyTemplate": "category_show_body",
		"Category":     category,
	})
	return ctx.Response().View().Make("category_show.tmpl", data)
}

func (r *CategoryController) Store(ctx contracthttp.Context) contracthttp.Response {
	validator, err := ctx.Request().Validate(map[string]string{
		"name":        "required|max:100",
		"description": "max:500",
	})
	if err != nil {
		websupport.FlashError(ctx, "Validasi kategori gagal diproses.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/categories")
	}

	if validator.Fails() {
		websupport.FlashValidationErrors(ctx, validator.Errors())
		websupport.FlashOldInput(ctx, ctx.Request().All())
		return ctx.Response().Redirect(nethttp.StatusFound, "/categories")
	}

	name := strings.TrimSpace(ctx.Request().Input("name"))
	description := strings.TrimSpace(ctx.Request().Input("description"))

	exists, err := facades.Orm().Query().Model(&models.Category{}).
		Where("LOWER(name) = LOWER(?)", name).
		Exists()
	if err != nil {
		websupport.FlashError(ctx, "Gagal mengecek kategori.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/categories")
	}
	if exists {
		websupport.FlashError(ctx, "Nama kategori sudah digunakan.")
		websupport.FlashOldInput(ctx, ctx.Request().All())
		return ctx.Response().Redirect(nethttp.StatusFound, "/categories")
	}

	category := models.Category{
		Name:        name,
		Description: description,
	}

	if err := facades.Orm().Query().Create(&category); err != nil {
		websupport.FlashError(ctx, "Gagal menyimpan kategori.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/categories")
	}

	websupport.FlashSuccess(ctx, "Kategori berhasil ditambahkan.")
	return ctx.Response().Redirect(nethttp.StatusFound, "/categories")
}

func (r *CategoryController) Update(ctx contracthttp.Context) contracthttp.Response {
	id := uint(ctx.Request().RouteInt64("id"))
	if id == 0 {
		websupport.FlashError(ctx, "Kategori tidak valid.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/categories")
	}

	validator, err := ctx.Request().Validate(map[string]string{
		"name":        "required|max:100",
		"description": "max:500",
	})
	if err != nil {
		websupport.FlashError(ctx, "Validasi kategori gagal diproses.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/categories")
	}
	if validator.Fails() {
		websupport.FlashValidationErrors(ctx, validator.Errors())
		websupport.FlashOldInput(ctx, ctx.Request().All())
		return ctx.Response().Redirect(nethttp.StatusFound, fmt.Sprintf("/categories?edit=%d", id))
	}

	name := strings.TrimSpace(ctx.Request().Input("name"))
	description := strings.TrimSpace(ctx.Request().Input("description"))

	exists, err := facades.Orm().Query().Model(&models.Category{}).
		Where("LOWER(name) = LOWER(?)", name).
		Where("id <> ?", id).
		Exists()
	if err != nil {
		websupport.FlashError(ctx, "Gagal mengecek kategori.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/categories")
	}
	if exists {
		websupport.FlashError(ctx, "Nama kategori sudah digunakan.")
		websupport.FlashOldInput(ctx, ctx.Request().All())
		return ctx.Response().Redirect(nethttp.StatusFound, fmt.Sprintf("/categories?edit=%d", id))
	}

	var category models.Category
	if err := facades.Orm().Query().Where("id", id).First(&category); err != nil {
		websupport.FlashError(ctx, "Kategori tidak ditemukan.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/categories")
	}

	category.Name = name
	category.Description = description
	if err := facades.Orm().Query().Save(&category); err != nil {
		websupport.FlashError(ctx, "Gagal memperbarui kategori.")
		return ctx.Response().Redirect(nethttp.StatusFound, fmt.Sprintf("/categories?edit=%d", id))
	}

	websupport.FlashSuccess(ctx, "Kategori berhasil diperbarui.")
	return ctx.Response().Redirect(nethttp.StatusFound, "/categories")
}

func (r *CategoryController) Destroy(ctx contracthttp.Context) contracthttp.Response {
	id := uint(ctx.Request().RouteInt64("id"))
	if id == 0 {
		websupport.FlashError(ctx, "Kategori tidak valid.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/categories")
	}

	totalProducts, err := facades.Orm().Query().Model(&models.Product{}).
		Where("category_id", id).
		Count()
	if err != nil {
		websupport.FlashError(ctx, "Gagal memeriksa data produk.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/categories")
	}

	if totalProducts > 0 {
		websupport.FlashError(ctx, "Kategori tidak bisa dihapus karena masih dipakai produk.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/categories")
	}

	if _, err := facades.Orm().Query().Where("id", id).Delete(&models.Category{}); err != nil {
		websupport.FlashError(ctx, "Gagal menghapus kategori.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/categories")
	}

	websupport.FlashSuccess(ctx, "Kategori berhasil dihapus.")
	return ctx.Response().Redirect(nethttp.StatusFound, "/categories")
}
