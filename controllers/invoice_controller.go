package controllers

import (
	"errors"
	"net/http"

	"finance-api/config"
	"finance-api/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type InvoiceDetailRequest struct {
	ItemName string  `json:"item_name" binding:"required"`
	Qty      int     `json:"qty" binding:"required,gt=0"`
	Price    float64 `json:"price" binding:"required,gt=0"`
}

type InvoiceRequest struct {
	Name    string                 `json:"name" binding:"required,min=3"`
	Type    string                 `json:"type" binding:"required,eq=pemasukan"`
	Date    string                 `json:"date" binding:"required,datetime=2006-01-02"`
	Details []InvoiceDetailRequest `json:"details" binding:"required,dive"`
}

// GetInvoices godoc
func GetInvoices(c *gin.Context) {
	var invoices []models.Invoice

	// Preload Details to include them in the response JSON
	if err := config.DB.Preload("Details").Find(&invoices).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil data invoice"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  invoices,
		"total": len(invoices),
	})
}

// GetInvoiceByID godoc
func GetInvoiceByID(c *gin.Context) {
	var invoice models.Invoice

	if err := config.DB.Preload("Details").First(&invoice, c.Param("id")).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": "Data tidak ditemukan"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil data"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": invoice})
}

// CreateInvoice godoc
func CreateInvoice(c *gin.Context) {
	var req InvoiceRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, validationErrors(err))
		return
	}

	t, _ := parseDate(req.Date)

	var details []models.InvoiceDetail
	var totalNominal float64 = 0

	for _, item := range req.Details {
		total := float64(item.Qty) * item.Price
		details = append(details, models.InvoiceDetail{
			ItemName: item.ItemName,
			Qty:      item.Qty,
			Price:    item.Price,
			Total:    total,
		})
		totalNominal += total
	}

	invoice := models.Invoice{
		Name:    req.Name,
		Details: details,
		Nominal: totalNominal, // Auto calculated
		Type:    req.Type,
		Date:    t,
	}

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		// 1. Simpan Invoice & Details (Gorm akan otomatis menyimpan relasi Details)
		if err := tx.Create(&invoice).Error; err != nil {
			return err
		}

		// 2. Simpan juga ke transaksi Finance sebagai pemasukan
		finance := models.Finance{
			Name:    "[INVOICE] " + invoice.Name,
			Nominal: invoice.Nominal,
			Type:    "pemasukan",
			Date:    invoice.Date,
		}

		if err := tx.Create(&finance).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menyimpan Invoice"})
		return
	}

	// Fetch ulang untuk response lengkap
	config.DB.Preload("Details").First(&invoice, invoice.ID)

	c.JSON(http.StatusCreated, gin.H{
		"message": "Invoice berhasil dibuat dan masuk ke Keuangan",
		"data":    invoice,
	})
}

// UpdateInvoice godoc
func UpdateInvoice(c *gin.Context) {
	var invoice models.Invoice

	if err := config.DB.First(&invoice, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Data tidak ditemukan"})
		return
	}

	var req InvoiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, validationErrors(err))
		return
	}

	t, _ := parseDate(req.Date)

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		// Hapus detail lama agar bersih, lalu insert ulang detail baru
		tx.Where("invoice_id = ?", invoice.ID).Delete(&models.InvoiceDetail{})

		var details []models.InvoiceDetail
		var totalNominal float64 = 0

		for _, item := range req.Details {
			total := float64(item.Qty) * item.Price
			details = append(details, models.InvoiceDetail{
				InvoiceID: invoice.ID,
				ItemName:  item.ItemName,
				Qty:       item.Qty,
				Price:     item.Price,
				Total:     total,
			})
			totalNominal += total
		}
		if err := tx.Create(&details).Error; err != nil {
			return err
		}

		// Update Invoice Data
		updates := models.Invoice{
			Name:    req.Name,
			Nominal: totalNominal,
			Type:    req.Type,
			Date:    t,
		}
		if err := tx.Model(&invoice).Updates(updates).Error; err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memperbarui data"})
		return
	}

	config.DB.Preload("Details").First(&invoice, invoice.ID)
	c.JSON(http.StatusOK, gin.H{
		"message": "Data berhasil diperbarui",
		"data":    invoice,
	})
}

// DeleteInvoice godoc
func DeleteInvoice(c *gin.Context) {
	var invoice models.Invoice

	if err := config.DB.First(&invoice, c.Param("id")).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"message": "Data tidak ditemukan"})
		return
	}

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		// Hapus detailnya (bisa juga otomatis kalau onDelete cascade di DB)
		if err := tx.Where("invoice_id = ?", invoice.ID).Delete(&models.InvoiceDetail{}).Error; err != nil {
			return err
		}
		if err := tx.Delete(&invoice).Error; err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menghapus data"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}
