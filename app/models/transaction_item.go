package models

import (
	"github.com/goravel/framework/database/orm"
)

type TransactionItem struct {
	orm.Model
	TransactionID uint        `gorm:"column:transaction_id;not null;index" json:"transaction_id"`
	Transaction   Transaction `gorm:"foreignKey:TransactionID" json:"transaction,omitempty"`
	ProductID     uint        `gorm:"column:product_id;not null;index" json:"product_id"`
	Product       Product     `gorm:"foreignKey:ProductID" json:"product,omitempty"`
	Quantity      int64       `gorm:"column:quantity;not null;default:1" json:"quantity"`
	Price         int64       `gorm:"column:price;not null;default:0" json:"price"`
	Subtotal      int64       `gorm:"column:subtotal;not null;default:0" json:"subtotal"`
}
