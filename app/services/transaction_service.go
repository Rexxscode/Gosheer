package services

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/goravel/framework/contracts/database/orm"
	contracthttp "github.com/goravel/framework/contracts/http"
	"github.com/spf13/cast"

	"goravel/app/models"
)

const cartSessionKey = "gosheer_cart"

var (
	ErrCartEmpty           = errors.New("keranjang masih kosong")
	ErrPaymentInsufficient = errors.New("jumlah bayar kurang dari total belanja")
)

type CartItem struct {
	ProductID uint
	Name      string
	Price     int64
	Stock     int64
	Quantity  int64
	Subtotal  int64
}

type CartSummary struct {
	Items      []CartItem
	Total      int64
	TotalItems int64
}

type CheckoutInput struct {
	UserID     uint
	PaidAmount int64
}

type CheckoutResult struct {
	Transaction models.Transaction
	Items       []models.TransactionItem
}

type TransactionService interface {
	GetCart(ctx contracthttp.Context) (CartSummary, error)
	AddToCart(ctx contracthttp.Context, productID uint, quantity int64) error
	UpdateCart(ctx contracthttp.Context, productID uint, quantity int64) error
	RemoveFromCart(ctx contracthttp.Context, productID uint) error
	ClearCart(ctx contracthttp.Context)
	Checkout(ctx contracthttp.Context, input CheckoutInput) (CheckoutResult, error)
}

type transactionService struct {
	orm orm.Orm
}

func NewTransactionService(orm orm.Orm) TransactionService {
	return &transactionService{orm: orm}
}

func (s *transactionService) GetCart(ctx contracthttp.Context) (CartSummary, error) {
	cart := readCart(ctx)
	return s.buildSummary(cart)
}

func (s *transactionService) AddToCart(ctx contracthttp.Context, productID uint, quantity int64) error {
	if productID == 0 {
		return errors.New("produk tidak valid")
	}
	if quantity < 1 {
		return errors.New("jumlah minimal 1")
	}

	var product models.Product
	if err := s.orm.Query().Where("id", productID).First(&product); err != nil {
		return errors.New("produk tidak ditemukan")
	}
	if product.Stock < 1 {
		return fmt.Errorf("stok %s habis", product.Name)
	}

	cart := readCart(ctx)
	currentQty := cart[strconv.FormatUint(uint64(productID), 10)]
	newQty := currentQty + quantity
	if newQty > product.Stock {
		return fmt.Errorf("stok %s tidak mencukupi", product.Name)
	}

	cart[strconv.FormatUint(uint64(productID), 10)] = newQty
	writeCart(ctx, cart)
	return nil
}

func (s *transactionService) UpdateCart(ctx contracthttp.Context, productID uint, quantity int64) error {
	if productID == 0 {
		return errors.New("produk tidak valid")
	}

	cart := readCart(ctx)
	key := strconv.FormatUint(uint64(productID), 10)
	if quantity <= 0 {
		delete(cart, key)
		writeCart(ctx, cart)
		return nil
	}

	var product models.Product
	if err := s.orm.Query().Where("id", productID).First(&product); err != nil {
		return errors.New("produk tidak ditemukan")
	}
	if quantity > product.Stock {
		return fmt.Errorf("stok %s tidak mencukupi", product.Name)
	}

	cart[key] = quantity
	writeCart(ctx, cart)
	return nil
}

func (s *transactionService) RemoveFromCart(ctx contracthttp.Context, productID uint) error {
	cart := readCart(ctx)
	delete(cart, strconv.FormatUint(uint64(productID), 10))
	writeCart(ctx, cart)
	return nil
}

func (s *transactionService) ClearCart(ctx contracthttp.Context) {
	if session := ctx.Request().Session(); session != nil {
		session.Put(cartSessionKey, map[string]int64{})
	}
}

func (s *transactionService) Checkout(ctx contracthttp.Context, input CheckoutInput) (CheckoutResult, error) {
	result := CheckoutResult{}
	cart := readCart(ctx)
	if len(cart) == 0 {
		return result, ErrCartEmpty
	}

	summary, err := s.buildSummary(cart)
	if err != nil {
		return result, err
	}
	if len(summary.Items) == 0 {
		return result, ErrCartEmpty
	}
	if input.PaidAmount < summary.Total {
		return result, ErrPaymentInsufficient
	}

	now := time.Now()
	transaction := models.Transaction{
		UserID:          input.UserID,
		InvoiceNumber:   fmt.Sprintf("GSH-%s-%03d", now.Format("20060102150405"), now.Nanosecond()%1000),
		TotalAmount:     summary.Total,
		PaidAmount:      input.PaidAmount,
		ChangeAmount:    input.PaidAmount - summary.Total,
		TransactionDate: now,
	}

	items := make([]models.TransactionItem, 0, len(summary.Items))

	err = s.orm.Transaction(func(tx orm.Query) error {
		ids := make([]any, 0, len(summary.Items))
		for _, item := range summary.Items {
			ids = append(ids, item.ProductID)
		}

		// Lock products inside the same transaction to keep stock updates safe.
		var products []models.Product
		if err := tx.Model(&models.Product{}).WhereIn("id", ids).LockForUpdate().Get(&products); err != nil {
			return err
		}

		productMap := make(map[uint]models.Product, len(products))
		for _, product := range products {
			productMap[product.ID] = product
		}

		for _, item := range summary.Items {
			product, exists := productMap[item.ProductID]
			if !exists {
				return fmt.Errorf("produk dengan ID %d tidak ditemukan", item.ProductID)
			}
			if product.Stock < item.Quantity {
				return fmt.Errorf("stok produk %s tidak mencukupi", product.Name)
			}
		}

		if err := tx.Create(&transaction); err != nil {
			return err
		}

		for _, item := range summary.Items {
			product := productMap[item.ProductID]
			transactionItem := models.TransactionItem{
				TransactionID: transaction.ID,
				ProductID:     item.ProductID,
				Quantity:      item.Quantity,
				Price:         item.Price,
				Subtotal:      item.Subtotal,
			}

			if err := tx.Create(&transactionItem); err != nil {
				return err
			}

			if _, err := tx.Model(&models.Product{}).
				Where("id", item.ProductID).
				Update("stock", product.Stock-item.Quantity); err != nil {
				return err
			}

			items = append(items, transactionItem)
		}

		return nil
	})
	if err != nil {
		return result, err
	}

	s.ClearCart(ctx)
	result.Transaction = transaction
	result.Items = items
	return result, nil
}

func (s *transactionService) buildSummary(cart map[string]int64) (CartSummary, error) {
	summary := CartSummary{
		Items: []CartItem{},
	}
	if len(cart) == 0 {
		return summary, nil
	}

	ids := make([]any, 0, len(cart))
	for rawID := range cart {
		id, err := strconv.ParseUint(rawID, 10, 64)
		if err != nil {
			continue
		}
		ids = append(ids, uint(id))
	}
	if len(ids) == 0 {
		return summary, nil
	}

	var products []models.Product
	if err := s.orm.Query().WhereIn("id", ids).Get(&products); err != nil {
		return summary, err
	}

	for _, product := range products {
		qty := cart[strconv.FormatUint(uint64(product.ID), 10)]
		if qty < 1 {
			continue
		}
		if qty > product.Stock {
			qty = product.Stock
		}
		item := CartItem{
			ProductID: product.ID,
			Name:      product.Name,
			Price:     product.Price,
			Stock:     product.Stock,
			Quantity:  qty,
			Subtotal:  product.Price * qty,
		}
		summary.Items = append(summary.Items, item)
		summary.Total += item.Subtotal
		summary.TotalItems += item.Quantity
	}

	sort.Slice(summary.Items, func(i, j int) bool {
		return strings.ToLower(summary.Items[i].Name) < strings.ToLower(summary.Items[j].Name)
	})

	return summary, nil
}

func readCart(ctx contracthttp.Context) map[string]int64 {
	result := map[string]int64{}
	session := ctx.Request().Session()
	if session == nil {
		return result
	}

	raw := session.Get(cartSessionKey, map[string]int64{})
	switch typed := raw.(type) {
	case map[string]int64:
		return typed
	case map[string]int:
		for key, value := range typed {
			result[key] = int64(value)
		}
	case map[string]any:
		for key, value := range typed {
			result[key] = cast.ToInt64(value)
		}
	case map[any]any:
		for key, value := range typed {
			result[fmt.Sprint(key)] = cast.ToInt64(value)
		}
	}

	return result
}

func writeCart(ctx contracthttp.Context, cart map[string]int64) {
	if session := ctx.Request().Session(); session != nil {
		session.Put(cartSessionKey, cart)
	}
}
