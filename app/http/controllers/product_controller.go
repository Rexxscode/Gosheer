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

type ProductController struct{}

func NewProductController() *ProductController {
	return &ProductController{}
}

func (r *ProductController) Index(ctx contracthttp.Context) contracthttp.Response {
	page := appsupport.NormalizePage(ctx.Request().QueryInt("page", 1))
	const perPage = 10

	var products []models.Product
	var total int64
	err := facades.Orm().Query().Model(&models.Product{}).
		With("Category").
		OrderByDesc("id").
		Paginate(page, perPage, &products, &total)
	if err != nil {
		websupport.FlashError(ctx, "Gagal memuat data produk.")
	}

	rows := make([]map[string]any, 0, len(products))
	for _, product := range products {
		rows = append(rows, map[string]any{
			"ID":          product.ID,
			"Name":        product.Name,
			"Category":    product.Category.Name,
			"Price":       product.Price,
			"PriceLabel":  appsupport.Rupiah(product.Price),
			"Stock":       product.Stock,
			"Description": product.Description,
		})
	}

	pagination := appsupport.NewPagination(page, perPage, total)

	data := websupport.BuildViewData(ctx, "Produk")
	data = websupport.MergeViewData(data, map[string]any{
		"BodyTemplate": "products_body",
		"Products":     rows,
		"Pagination":   pagination,
	})

	return ctx.Response().View().Make("products_index.tmpl", data)
}

func (r *ProductController) Create(ctx contracthttp.Context) contracthttp.Response {
	categories, err := r.loadCategories()
	if err != nil {
		websupport.FlashError(ctx, "Gagal memuat kategori.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/products")
	}

	data := websupport.BuildViewData(ctx, "Tambah Produk")
	data = websupport.MergeViewData(data, map[string]any{
		"BodyTemplate": "products_form_body",
		"Mode":         "create",
		"FormAction":   "/products",
		"Categories":   categories,
		"Product":      models.Product{},
	})
	return ctx.Response().View().Make("products_form.tmpl", data)
}

func (r *ProductController) Show(ctx contracthttp.Context) contracthttp.Response {
	id := uint(ctx.Request().RouteInt64("id"))
	if id == 0 {
		websupport.FlashError(ctx, "Produk tidak ditemukan.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/products")
	}
	return ctx.Response().Redirect(nethttp.StatusFound, fmt.Sprintf("/products/%d/edit", id))
}

func (r *ProductController) Store(ctx contracthttp.Context) contracthttp.Response {
	validator, err := ctx.Request().Validate(map[string]string{
		"name":        "required|max:120",
		"category_id": "required|integer|min:1",
		"price":       "required|numeric|min:1",
		"stock":       "required|integer|min:0",
		"description": "max:1000",
	})
	if err != nil {
		websupport.FlashError(ctx, "Validasi produk gagal diproses.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/products/create")
	}
	if validator.Fails() {
		websupport.FlashValidationErrors(ctx, validator.Errors())
		websupport.FlashOldInput(ctx, ctx.Request().All())
		return ctx.Response().Redirect(nethttp.StatusFound, "/products/create")
	}

	product, err := r.parseProductInput(ctx)
	if err != nil {
		websupport.FlashError(ctx, err.Error())
		websupport.FlashOldInput(ctx, ctx.Request().All())
		return ctx.Response().Redirect(nethttp.StatusFound, "/products/create")
	}

	if err := facades.Orm().Query().Create(&product); err != nil {
		websupport.FlashError(ctx, "Gagal menambahkan produk.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/products/create")
	}

	websupport.FlashSuccess(ctx, "Produk berhasil ditambahkan.")
	return ctx.Response().Redirect(nethttp.StatusFound, "/products")
}

func (r *ProductController) Edit(ctx contracthttp.Context) contracthttp.Response {
	id := uint(ctx.Request().RouteInt64("id"))
	if id == 0 {
		websupport.FlashError(ctx, "Produk tidak ditemukan.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/products")
	}

	var product models.Product
	if err := facades.Orm().Query().Where("id", id).First(&product); err != nil {
		websupport.FlashError(ctx, "Produk tidak ditemukan.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/products")
	}

	categories, err := r.loadCategories()
	if err != nil {
		websupport.FlashError(ctx, "Gagal memuat kategori.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/products")
	}

	data := websupport.BuildViewData(ctx, "Edit Produk")
	data = websupport.MergeViewData(data, map[string]any{
		"BodyTemplate": "products_form_body",
		"Mode":         "edit",
		"FormAction":   fmt.Sprintf("/products/%d/update", product.ID),
		"Categories":   categories,
		"Product":      product,
	})
	return ctx.Response().View().Make("products_form.tmpl", data)
}

func (r *ProductController) Update(ctx contracthttp.Context) contracthttp.Response {
	id := uint(ctx.Request().RouteInt64("id"))
	if id == 0 {
		websupport.FlashError(ctx, "Produk tidak valid.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/products")
	}

	validator, err := ctx.Request().Validate(map[string]string{
		"name":        "required|max:120",
		"category_id": "required|integer|min:1",
		"price":       "required|numeric|min:1",
		"stock":       "required|integer|min:0",
		"description": "max:1000",
	})
	if err != nil {
		websupport.FlashError(ctx, "Validasi produk gagal diproses.")
		return ctx.Response().Redirect(nethttp.StatusFound, fmt.Sprintf("/products/%d/edit", id))
	}
	if validator.Fails() {
		websupport.FlashValidationErrors(ctx, validator.Errors())
		websupport.FlashOldInput(ctx, ctx.Request().All())
		return ctx.Response().Redirect(nethttp.StatusFound, fmt.Sprintf("/products/%d/edit", id))
	}

	parsed, err := r.parseProductInput(ctx)
	if err != nil {
		websupport.FlashError(ctx, err.Error())
		websupport.FlashOldInput(ctx, ctx.Request().All())
		return ctx.Response().Redirect(nethttp.StatusFound, fmt.Sprintf("/products/%d/edit", id))
	}

	var product models.Product
	if err := facades.Orm().Query().Where("id", id).First(&product); err != nil {
		websupport.FlashError(ctx, "Produk tidak ditemukan.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/products")
	}

	product.Name = parsed.Name
	product.CategoryID = parsed.CategoryID
	product.Price = parsed.Price
	product.Stock = parsed.Stock
	product.Description = parsed.Description

	if err := facades.Orm().Query().Save(&product); err != nil {
		websupport.FlashError(ctx, "Gagal memperbarui produk.")
		return ctx.Response().Redirect(nethttp.StatusFound, fmt.Sprintf("/products/%d/edit", id))
	}

	websupport.FlashSuccess(ctx, "Produk berhasil diperbarui.")
	return ctx.Response().Redirect(nethttp.StatusFound, "/products")
}

func (r *ProductController) Destroy(ctx contracthttp.Context) contracthttp.Response {
	id := uint(ctx.Request().RouteInt64("id"))
	if id == 0 {
		websupport.FlashError(ctx, "Produk tidak valid.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/products")
	}

	totalItems, err := facades.Orm().Query().Model(&models.TransactionItem{}).
		Where("product_id", id).
		Count()
	if err != nil {
		websupport.FlashError(ctx, "Gagal memeriksa riwayat transaksi produk.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/products")
	}

	if totalItems > 0 {
		websupport.FlashError(ctx, "Produk tidak bisa dihapus karena sudah memiliki riwayat transaksi.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/products")
	}

	if _, err := facades.Orm().Query().Where("id", id).Delete(&models.Product{}); err != nil {
		websupport.FlashError(ctx, "Gagal menghapus produk.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/products")
	}

	websupport.FlashSuccess(ctx, "Produk berhasil dihapus.")
	return ctx.Response().Redirect(nethttp.StatusFound, "/products")
}

func (r *ProductController) parseProductInput(ctx contracthttp.Context) (models.Product, error) {
	name := strings.TrimSpace(ctx.Request().Input("name"))
	description := strings.TrimSpace(ctx.Request().Input("description"))
	categoryID := uint(ctx.Request().InputInt64("category_id"))
	price := ctx.Request().InputInt64("price")
	stock := ctx.Request().InputInt64("stock")

	if categoryID == 0 {
		return models.Product{}, fmt.Errorf("kategori produk wajib dipilih")
	}
	if price <= 0 {
		return models.Product{}, fmt.Errorf("harga produk minimal 1")
	}
	if stock < 0 {
		return models.Product{}, fmt.Errorf("stok tidak boleh negatif")
	}

	var category models.Category
	if err := facades.Orm().Query().Where("id", categoryID).First(&category); err != nil {
		return models.Product{}, fmt.Errorf("kategori tidak ditemukan")
	}

	return models.Product{
		Name:        name,
		CategoryID:  categoryID,
		Price:       price,
		Stock:       stock,
		Description: description,
	}, nil
}

func (r *ProductController) loadCategories() ([]models.Category, error) {
	var categories []models.Category
	err := facades.Orm().Query().Model(&models.Category{}).
		OrderBy("name").
		Get(&categories)
	return categories, err
}
