package models

import (
	"github.com/goravel/framework/database/orm"
)

type Category struct {
	orm.Model
	Name        string    `gorm:"column:name;size:100;uniqueIndex;not null" json:"name"`
	Description string    `gorm:"column:description;type:text" json:"description"`
	Products    []Product `gorm:"foreignKey:CategoryID" json:"products,omitempty"`
}
