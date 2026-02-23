package controllers

import (
	"fmt"
	"time"

	contracthttp "github.com/goravel/framework/contracts/http"

	"goravel/app/facades"
	websupport "goravel/app/http/support"
	"goravel/app/models"
	appsupport "goravel/app/support"
)

type DashboardController struct{}

type dashboardTopProductRow struct {
	Name         string `json:"name"`
	TotalSold    int64  `json:"total_sold"`
	TotalRevenue int64  `json:"total_revenue"`
}

type dashboardTrendRow struct {
	TransactionDate time.Time `json:"transaction_date"`
	Revenue         int64     `json:"revenue"`
	TxCount         int64     `json:"tx_count"`
}

type dashboardCategoryRow struct {
	Name         string `json:"name"`
	TotalSold    int64  `json:"total_sold"`
	TotalRevenue int64  `json:"total_revenue"`
}

func NewDashboardController() *DashboardController {
	return &DashboardController{}
}

func (r *DashboardController) Index(ctx contracthttp.Context) contracthttp.Response {
	now := time.Now()
	today := now.Format("2006-01-02")
	yesterday := now.AddDate(0, 0, -1).Format("2006-01-02")
	trendStart := now.AddDate(0, 0, -13)
	trendStartDate := trendStart.Format("2006-01-02")
	trendEndDate := now.Format("2006-01-02")
	categoryStartDate := now.AddDate(0, 0, -29).Format("2006-01-02")
	loadWarning := false

	todaySales, _ := facades.Orm().Query().Model(&models.Transaction{}).
		Where("transaction_date", today).
		Count()

	var todayRevenue int64
	_ = facades.Orm().Query().Model(&models.Transaction{}).
		Where("transaction_date", today).
		Sum("total_amount", &todayRevenue)

	var totalRevenue int64
	_ = facades.Orm().Query().Model(&models.Transaction{}).
		Sum("total_amount", &totalRevenue)

	totalTransactions, _ := facades.Orm().Query().Model(&models.Transaction{}).Count()
	productCount, _ := facades.Orm().Query().Model(&models.Product{}).Count()
	categoryCount, _ := facades.Orm().Query().Model(&models.Category{}).Count()
	lowStockCount, _ := facades.Orm().Query().Model(&models.Product{}).Where("stock > ? AND stock <= ?", 0, 5).Count()
	outOfStockCount, _ := facades.Orm().Query().Model(&models.Product{}).Where("stock <= ?", 0).Count()

	var yesterdayRevenue int64
	_ = facades.Orm().Query().Model(&models.Transaction{}).
		Where("transaction_date", yesterday).
		Sum("total_amount", &yesterdayRevenue)

	var topProducts []dashboardTopProductRow
	if err := facades.Orm().Query().
		Table("transaction_items as ti").
		SelectRaw("p.name as name, COALESCE(SUM(ti.quantity), 0) as total_sold, COALESCE(SUM(ti.subtotal), 0) as total_revenue").
		Join("JOIN products p ON p.id = ti.product_id").
		GroupBy("p.id", "p.name").
		OrderByDesc("total_sold").
		Limit(5).
		Get(&topProducts); err != nil {
		loadWarning = true
	}

	topProductName := "Belum ada transaksi"
	var topProductSold int64
	if len(topProducts) > 0 {
		topProductName = topProducts[0].Name
		topProductSold = topProducts[0].TotalSold
	}

	maxSold := int64(0)
	for _, row := range topProducts {
		if row.TotalSold > maxSold {
			maxSold = row.TotalSold
		}
	}

	topProductRows := make([]map[string]any, 0, len(topProducts))
	for _, row := range topProducts {
		soldPercent := 0
		if maxSold > 0 {
			soldPercent = int((row.TotalSold * 100) / maxSold)
			if soldPercent < 10 {
				soldPercent = 10
			}
		}

		topProductRows = append(topProductRows, map[string]any{
			"Name":              row.Name,
			"TotalSold":         row.TotalSold,
			"TotalRevenue":      row.TotalRevenue,
			"TotalRevenueLabel": appsupport.Rupiah(row.TotalRevenue),
			"SoldPercent":       soldPercent,
		})
	}

	var trendRows []dashboardTrendRow
	if err := facades.Orm().Query().
		Table("transactions").
		SelectRaw("transaction_date, COALESCE(SUM(total_amount), 0) as revenue, COUNT(*) as tx_count").
		WhereBetween("transaction_date", trendStartDate, trendEndDate).
		GroupBy("transaction_date").
		OrderBy("transaction_date").
		Get(&trendRows); err != nil {
		loadWarning = true
	}

	trendMap := make(map[string]dashboardTrendRow, len(trendRows))
	for _, row := range trendRows {
		trendMap[row.TransactionDate.Format("2006-01-02")] = row
	}

	revenueTrend := make([]map[string]any, 0, 14)
	for i := 0; i < 14; i++ {
		dateCursor := trendStart.AddDate(0, 0, i)
		key := dateCursor.Format("2006-01-02")
		row := trendMap[key]

		revenueTrend = append(revenueTrend, map[string]any{
			"DateLabel":    dateCursor.Format("02 Jan"),
			"Revenue":      row.Revenue,
			"TxCount":      row.TxCount,
			"RevenueLabel": appsupport.Rupiah(row.Revenue),
		})
	}

	var categoryRows []dashboardCategoryRow
	if err := facades.Orm().Query().
		Table("transaction_items as ti").
		SelectRaw("c.name as name, COALESCE(SUM(ti.quantity), 0) as total_sold, COALESCE(SUM(ti.subtotal), 0) as total_revenue").
		Join("JOIN products p ON p.id = ti.product_id").
		Join("JOIN categories c ON c.id = p.category_id").
		Join("JOIN transactions t ON t.id = ti.transaction_id").
		WhereBetween("t.transaction_date", categoryStartDate, trendEndDate).
		GroupBy("c.id", "c.name").
		OrderByDesc("total_revenue").
		Limit(6).
		Get(&categoryRows); err != nil {
		loadWarning = true
	}

	categoryPerformance := make([]map[string]any, 0, len(categoryRows))
	for _, row := range categoryRows {
		categoryPerformance = append(categoryPerformance, map[string]any{
			"Name":              row.Name,
			"TotalSold":         row.TotalSold,
			"TotalRevenue":      row.TotalRevenue,
			"TotalRevenueLabel": appsupport.Rupiah(row.TotalRevenue),
		})
	}

	var recentTransactions []models.Transaction
	if err := facades.Orm().Query().Model(&models.Transaction{}).
		With("User").
		OrderByDesc("id").
		Limit(5).
		Get(&recentTransactions); err != nil {
		loadWarning = true
	}

	recentRows := make([]map[string]any, 0, len(recentTransactions))
	for _, tx := range recentTransactions {
		recentRows = append(recentRows, map[string]any{
			"InvoiceNumber": tx.InvoiceNumber,
			"CashierName":   tx.User.Name,
			"DateLabel":     appsupport.DateTimeID(tx.TransactionDate),
			"TotalLabel":    appsupport.Rupiah(tx.TotalAmount),
		})
	}

	averageTransaction := int64(0)
	if totalTransactions > 0 {
		averageTransaction = totalRevenue / totalTransactions
	}

	revenueGrowth := "0%"
	isRevenueUp := false
	isRevenueDown := false
	if yesterdayRevenue == 0 {
		if todayRevenue > 0 {
			revenueGrowth = "+100%"
			isRevenueUp = true
		}
	} else {
		growthValue := float64(todayRevenue-yesterdayRevenue) / float64(yesterdayRevenue) * 100
		revenueGrowth = fmt.Sprintf("%+.1f%%", growthValue)
		isRevenueUp = growthValue > 0
		isRevenueDown = growthValue < 0
	}

	inventoryHealth := 100
	if productCount > 0 {
		inventoryHealth = int(((productCount - outOfStockCount) * 100) / productCount)
	}

	dashboardWarning := ""
	if loadWarning {
		dashboardWarning = "Sebagian data dashboard tidak dapat dimuat sepenuhnya."
	}

	data := websupport.BuildViewData(ctx, "Dashboard")
	data = websupport.MergeViewData(data, map[string]any{
		"BodyTemplate":           "dashboard_body",
		"TodaySales":             todaySales,
		"TodayRevenue":           appsupport.Rupiah(todayRevenue),
		"TodayRevenueRaw":        todayRevenue,
		"TotalRevenue":           appsupport.Rupiah(totalRevenue),
		"TotalRevenueRaw":        totalRevenue,
		"TotalTransactions":      totalTransactions,
		"AverageTransaction":     appsupport.Rupiah(averageTransaction),
		"ProductCount":           productCount,
		"CategoryCount":          categoryCount,
		"LowStockCount":          lowStockCount,
		"OutOfStockCount":        outOfStockCount,
		"InventoryHealthPercent": inventoryHealth,
		"TopProductName":         topProductName,
		"TopProductTotalSold":    topProductSold,
		"TopProducts":            topProductRows,
		"RevenueTrend":           revenueTrend,
		"TrendRangeLabel":        trendStart.Format("02 Jan 2006") + " - " + now.Format("02 Jan 2006"),
		"CategoryPerformance":    categoryPerformance,
		"HasCategoryData":        len(categoryPerformance) > 0,
		"RecentTransactions":     recentRows,
		"DashboardWarning":       dashboardWarning,
		"TodayRevenueGrowth":     revenueGrowth,
		"IsRevenueUp":            isRevenueUp,
		"IsRevenueDown":          isRevenueDown,
	})

	return ctx.Response().View().Make("dashboard_index.tmpl", data)
}
