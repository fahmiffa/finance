package models

import "time"

type Finance struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `gorm:"size:100;not null" json:"name"`
	Nominal   float64   `gorm:"not null" json:"nominal"`
	Type      string    `gorm:"type:enum('pengeluaran','pemasukan');not null" json:"type"`
	Date      time.Time `gorm:"not null" json:"date"`

	CreatedAt time.Time
	UpdatedAt time.Time
}