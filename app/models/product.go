package models

import (
	"github.com/goravel/framework/database/orm"
)

type Product struct {
	orm.Model
	Name             string            `gorm:"column:name;size:120;not null" json:"name"`
	CategoryID       uint              `gorm:"column:category_id;not null;index" json:"category_id"`
	Category         Category          `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Price            int64             `gorm:"column:price;not null;default:0" json:"price"`
	Stock            int64             `gorm:"column:stock;not null;default:0" json:"stock"`
	Description      string            `gorm:"column:description;type:text" json:"description"`
	TransactionItems []TransactionItem `gorm:"foreignKey:ProductID" json:"transaction_items,omitempty"`
}
