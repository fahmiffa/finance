package models

import "time"

type InvoiceDetail struct {
	ID        uint    `gorm:"primaryKey" json:"id"`
	InvoiceID uint    `gorm:"index" json:"invoice_id"`
	ItemName  string  `gorm:"size:255;not null" json:"item_name"`
	Qty       int     `gorm:"not null;default:1" json:"qty"`
	Price     float64 `gorm:"not null" json:"price"`
	Total     float64 `gorm:"not null" json:"total"` // Qty * Price
}

type Invoice struct {
	ID      uint            `gorm:"primaryKey" json:"id"`
	Name    string          `gorm:"size:100;not null" json:"name"`
	Details []InvoiceDetail `gorm:"foreignKey:InvoiceID" json:"details"`
	Nominal float64         `gorm:"not null" json:"nominal"`
	Type    string          `gorm:"type:enum('pemasukan');not null;default:'pemasukan'" json:"type"`
	Date    time.Time       `gorm:"not null" json:"date"`

	CreatedAt time.Time
	UpdatedAt time.Time
}
