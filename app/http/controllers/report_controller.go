package controllers

import (
	nethttp "net/http"
	"time"

	contracthttp "github.com/goravel/framework/contracts/http"

	"goravel/app/facades"
	websupport "goravel/app/http/support"
	"goravel/app/models"
	appsupport "goravel/app/support"
)

type ReportController struct{}

func NewReportController() *ReportController {
	return &ReportController{}
}

func (r *ReportController) Index(ctx contracthttp.Context) contracthttp.Response {
	now := time.Now()
	defaultStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	startDate := ctx.Request().Query("start_date", defaultStart.Format("2006-01-02"))
	endDate := ctx.Request().Query("end_date", now.Format("2006-01-02"))

	start, errStart := time.Parse("2006-01-02", startDate)
	end, errEnd := time.Parse("2006-01-02", endDate)
	if errStart != nil || errEnd != nil || start.After(end) {
		websupport.FlashError(ctx, "Rentang tanggal tidak valid.")
		return ctx.Response().Redirect(nethttp.StatusFound, "/reports")
	}

	var transactions []models.Transaction
	if err := facades.Orm().Query().Model(&models.Transaction{}).
		With("User").
		WhereBetween("transaction_date", startDate, endDate).
		OrderByDesc("transaction_date").
		OrderByDesc("id").
		Get(&transactions); err != nil {
		websupport.FlashError(ctx, "Gagal memuat laporan transaksi.")
	}

	var periodRevenue int64
	_ = facades.Orm().Query().Model(&models.Transaction{}).
		WhereBetween("transaction_date", startDate, endDate).
		Sum("total_amount", &periodRevenue)

	type dailyRevenueRow struct {
		TransactionDate time.Time `json:"transaction_date"`
		TotalAmount     int64     `json:"total_amount"`
	}
	var dailyRows []dailyRevenueRow
	_ = facades.Orm().Query().
		Table("transactions").
		SelectRaw("transaction_date, COALESCE(SUM(total_amount), 0) as total_amount").
		WhereBetween("transaction_date", startDate, endDate).
		GroupBy("transaction_date").
		OrderBy("transaction_date").
		Get(&dailyRows)

	txRows := make([]map[string]any, 0, len(transactions))
	for _, tx := range transactions {
		txRows = append(txRows, map[string]any{
			"InvoiceNumber":    tx.InvoiceNumber,
			"Date":             appsupport.DateOnly(tx.TransactionDate),
			"Cashier":          tx.User.Name,
			"TotalAmountLabel": appsupport.Rupiah(tx.TotalAmount),
		})
	}

	daily := make([]map[string]any, 0, len(dailyRows))
	for _, row := range dailyRows {
		daily = append(daily, map[string]any{
			"Date":             appsupport.DateOnly(row.TransactionDate),
			"TotalAmountLabel": appsupport.Rupiah(row.TotalAmount),
		})
	}

	data := websupport.BuildViewData(ctx, "Laporan")
	data = websupport.MergeViewData(data, map[string]any{
		"BodyTemplate":       "reports_body",
		"StartDate":          startDate,
		"EndDate":            endDate,
		"Transactions":       txRows,
		"DailyRevenue":       daily,
		"PeriodRevenue":      periodRevenue,
		"PeriodRevenueLabel": appsupport.Rupiah(periodRevenue),
		"TransactionCount":   len(transactions),
	})
	return ctx.Response().View().Make("reports_index.tmpl", data)
}
