package controllers

import (
	"fmt"
	nethttp "net/http"

	contracthttp "github.com/goravel/framework/contracts/http"

	"goravel/app/facades"
	websupport "goravel/app/http/support"
	"goravel/app/models"
	"goravel/app/services"
	appsupport "goravel/app/support"
)

type TransactionController struct {
	service services.TransactionService
}

func NewTransactionController() *TransactionController {
	return &TransactionController{
		service: services.NewTransactionService(facades.Orm()),
	}
}

func (r *TransactionController) Index(ctx contracthttp.Context) contracthttp.Response {
	page := appsupport.NormalizePage(ctx.Request().QueryInt("page", 1))
	const perPage = 10

	var transactions []models.Transaction
	var total int64
	err := facades.Orm().Query().Model(&models.Transaction{}).
		With("User").
		OrderByDesc("id").
		Paginate(page, perPage, &transactions, &total)
	if err != nil {
		websupport.FlashError(ctx, "Gagal memuat riwayat transaksi.")
	}

	rows := make([]map[string]any, 0, len(transactions))
	for _, tx := range transactions {
		rows = append(rows, map[string]any{
			"ID":              tx.ID,
			"InvoiceNumber":   tx.InvoiceNumber,
			"CashierName":     tx.User.Name,
			"TransactionDate": appsupport.DateTimeID(tx.TransactionDate),
			"TotalAmount":     tx.TotalAmount,
			"TotalLabel":      appsupport.Rupiah(tx.TotalAmount),
			"PaidLabel":       appsupport.Rupiah(tx.PaidAmount),
			"ChangeLabel":     appsupport.Rupiah(tx.ChangeAmount),
		})
	}

	pagination := appsupport.NewPagination(page, perPage, total)

	data := websupport.BuildViewData(ctx, "Riwayat Transaksi")
	data = websupport.MergeViewData(data, map[string]any{
		"BodyTemplate": "transactions_index_body",
		"Transactions": rows,
		"Pagination":   pagination,
	})
	return ctx.Response().View().Make("transactions_index.tmpl", data)
}

func (r *TransactionController) Create(ctx contracthttp.Context) contracthttp.Response {
	page := appsupport.NormalizePage(ctx.Request().QueryInt("page", 1))
	const perPage = 10

	var products []models.Product
	var total int64
	err := facades.Orm().Query().Model(&models.Product{}).
		With("Category").
		Where("stock > ?", 0).
		OrderBy("name").
		Paginate(page, perPage, &products, &total)
	if err != nil {
		websupport.FlashError(ctx, "Gagal memuat daftar produk.")
	}

	productRows := make([]map[string]any, 0, len(products))
	for _, product := range products {
		productRows = append(productRows, map[string]any{
			"ID":         product.ID,
			"Name":       product.Name,
			"Category":   product.Category.Name,
			"Price":      product.Price,
			"PriceLabel": appsupport.Rupiah(product.Price),
			"Stock":      product.Stock,
		})
	}

	cart, err := r.service.GetCart(ctx)
	if err != nil {
		websupport.FlashError(ctx, "Gagal memuat keranjang transaksi.")
	}

	cartRows := make([]map[string]any, 0, len(cart.Items))
	for _, item := range cart.Items {
		cartRows = append(cartRows, map[string]any{
			"ProductID":       item.ProductID,
			"Name":            item.Name,
			"Price":           item.Price,
			"PriceLabel":      appsupport.Rupiah(item.Price),
			"Quantity":        item.Quantity,
			"Subtotal":        item.Subtotal,
			"SubtotalLabel":   appsupport.Rupiah(item.Subtotal),
			"MaxAvailableQty": item.Stock,
		})
	}

	pagination := appsupport.NewPagination(page, perPage, total)

	data := websupport.BuildViewData(ctx, "Transaksi Penjualan")
	data = websupport.MergeViewData(data, map[string]any{
		"BodyTemplate":   "transactions_create_body",
		"Products":       productRows,
		"Pagination":     pagination,
		"CartItems":      cartRows,
		"CartTotal":      cart.Total,
		"CartTotalLabel": appsupport.Rupiah(cart.Total),
		"CartTotalItems": cart.TotalItems,
	})
	return ctx.Response().View().Make("transactions_create.tmpl", data)
}

func (r *TransactionController) Show(ctx contracthttp.Context) contracthttp.Response {
	id := uint(ctx.Request().RouteInt64("id"))
	if id == 0 {
		websupport.FlashError(ctx, "Transaksi tidak ditemukan.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/transactions")
	}

	var transaction models.Transaction
	if err := facades.Orm().Query().Where("id", id).First(&transaction); err != nil {
		websupport.FlashError(ctx, "Transaksi tidak ditemukan.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/transactions")
	}

	var user models.User
	_ = facades.Orm().Query().Where("id", transaction.UserID).First(&user)

	var items []models.TransactionItem
	_ = facades.Orm().Query().Model(&models.TransactionItem{}).
		With("Product").
		Where("transaction_id", transaction.ID).
		Get(&items)

	itemRows := make([]map[string]any, 0, len(items))
	for _, item := range items {
		itemRows = append(itemRows, map[string]any{
			"ProductName":   item.Product.Name,
			"Quantity":      item.Quantity,
			"PriceLabel":    appsupport.Rupiah(item.Price),
			"SubtotalLabel": appsupport.Rupiah(item.Subtotal),
		})
	}

	data := websupport.BuildViewData(ctx, "Detail Transaksi")
	data = websupport.MergeViewData(data, map[string]any{
		"BodyTemplate":      "transactions_show_body",
		"TransactionID":     transaction.ID,
		"InvoiceNumber":     transaction.InvoiceNumber,
		"CashierName":       user.Name,
		"TransactionDate":   appsupport.DateTimeID(transaction.TransactionDate),
		"TotalAmountLabel":  appsupport.Rupiah(transaction.TotalAmount),
		"PaidAmountLabel":   appsupport.Rupiah(transaction.PaidAmount),
		"ChangeAmountLabel": appsupport.Rupiah(transaction.ChangeAmount),
		"Items":             itemRows,
	})
	return ctx.Response().View().Make("transactions_show.tmpl", data)
}

func (r *TransactionController) Store(ctx contracthttp.Context) contracthttp.Response {
	validator, err := ctx.Request().Validate(map[string]string{
		"paid_amount": "required|numeric|min:0",
	})
	if err != nil {
		websupport.FlashError(ctx, "Validasi pembayaran gagal diproses.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/transactions/create")
	}
	if validator.Fails() {
		websupport.FlashValidationErrors(ctx, validator.Errors())
		websupport.FlashOldInput(ctx, ctx.Request().All())
		return ctx.Response().Redirect(nethttp.StatusFound, "/transactions/create")
	}

	paidAmount := ctx.Request().InputInt64("paid_amount")

	var user models.User
	if err := facades.Auth(ctx).User(&user); err != nil {
		websupport.FlashError(ctx, "Sesi login tidak valid.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/login")
	}

	result, err := r.service.Checkout(ctx, services.CheckoutInput{
		UserID:     user.ID,
		PaidAmount: paidAmount,
	})
	if err != nil {
		websupport.FlashError(ctx, err.Error())
		websupport.FlashOldInput(ctx, map[string]any{"paid_amount": paidAmount})
		return ctx.Response().Redirect(nethttp.StatusFound, "/transactions/create")
	}

	websupport.FlashSuccess(ctx, fmt.Sprintf("Transaksi %s berhasil disimpan.", result.Transaction.InvoiceNumber))
	return ctx.Response().Redirect(nethttp.StatusFound, fmt.Sprintf("/transactions/%d", result.Transaction.ID))
}

func (r *TransactionController) AddToCart(ctx contracthttp.Context) contracthttp.Response {
	productID := uint(ctx.Request().InputInt64("product_id"))
	quantity := ctx.Request().InputInt64("quantity")
	if err := r.service.AddToCart(ctx, productID, quantity); err != nil {
		websupport.FlashError(ctx, err.Error())
	} else {
		websupport.FlashSuccess(ctx, "Produk berhasil ditambahkan ke keranjang.")
	}

	return ctx.Response().Redirect(nethttp.StatusFound, "/transactions/create")
}

func (r *TransactionController) UpdateCart(ctx contracthttp.Context) contracthttp.Response {
	productID := uint(ctx.Request().InputInt64("product_id"))
	quantity := ctx.Request().InputInt64("quantity")
	if err := r.service.UpdateCart(ctx, productID, quantity); err != nil {
		websupport.FlashError(ctx, err.Error())
	} else {
		websupport.FlashSuccess(ctx, "Keranjang berhasil diperbarui.")
	}

	return ctx.Response().Redirect(nethttp.StatusFound, "/transactions/create")
}

func (r *TransactionController) RemoveFromCart(ctx contracthttp.Context) contracthttp.Response {
	productID := uint(ctx.Request().InputInt64("product_id"))
	if err := r.service.RemoveFromCart(ctx, productID); err != nil {
		websupport.FlashError(ctx, err.Error())
	} else {
		websupport.FlashSuccess(ctx, "Produk dihapus dari keranjang.")
	}

	return ctx.Response().Redirect(nethttp.StatusFound, "/transactions/create")
}

func (r *TransactionController) ClearCart(ctx contracthttp.Context) contracthttp.Response {
	r.service.ClearCart(ctx)
	websupport.FlashSuccess(ctx, "Keranjang transaksi dikosongkan.")
	return ctx.Response().Redirect(nethttp.StatusFound, "/transactions/create")
}
