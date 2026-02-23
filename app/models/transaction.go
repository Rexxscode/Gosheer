package models

import (
	"time"

	"github.com/goravel/framework/database/orm"
)

type Transaction struct {
	orm.Model
	UserID          uint              `gorm:"column:user_id;not null;index" json:"user_id"`
	User            User              `gorm:"foreignKey:UserID" json:"user,omitempty"`
	InvoiceNumber   string            `gorm:"column:invoice_number;size:50;uniqueIndex;not null" json:"invoice_number"`
	TotalAmount     int64             `gorm:"column:total_amount;not null;default:0" json:"total_amount"`
	PaidAmount      int64             `gorm:"column:paid_amount;not null;default:0" json:"paid_amount"`
	ChangeAmount    int64             `gorm:"column:change_amount;not null;default:0" json:"change_amount"`
	TransactionDate time.Time         `gorm:"column:transaction_date;type:date;not null;index" json:"transaction_date"`
	Items           []TransactionItem `gorm:"foreignKey:TransactionID" json:"items,omitempty"`
}
