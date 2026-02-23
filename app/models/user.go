package models

import (
	"github.com/goravel/framework/database/orm"
)

type User struct {
	orm.Model
	Name         string        `gorm:"column:name;size:100;not null" json:"name"`
	Email        string        `gorm:"column:email;size:150;uniqueIndex;not null" json:"email"`
	Password     string        `gorm:"column:password;size:255;not null" json:"-"`
	Transactions []Transaction `gorm:"foreignKey:UserID" json:"transactions,omitempty"`
}
