package controllers

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"finance-api/config"
	"finance-api/models"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"gorm.io/gorm"
)

// FinanceRequest adalah struct validasi untuk Create dan Update
type FinanceRequest struct {
	Name    string  `json:"name"    binding:"required,min=3,max=100"`
	Nominal float64 `json:"nominal" binding:"required,gt=0"`
	Type    string  `json:"type"    binding:"required,oneof=pengeluaran pemasukan"`
	Date    string  `json:"date"    binding:"required,datetime=2006-01-02"`
}

// validationErrors mem-format pesan error validasi menjadi map yang ramah API
func validationErrors(err error) gin.H {
	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		errs := make(map[string]string, len(ve))
		for _, fe := range ve {
			field := strings.ToLower(fe.Field())
			switch fe.Tag() {
			case "required":
				errs[field] = "Field " + field + " wajib diisi"
			case "min":
				errs[field] = "Field " + field + " minimal " + fe.Param() + " karakter"
			case "max":
				errs[field] = "Field " + field + " maksimal " + fe.Param() + " karakter"
			case "gt":
				errs[field] = "Field " + field + " harus lebih besar dari " + fe.Param()
			case "oneof":
				errs[field] = "Field " + field + " harus salah satu dari: " + fe.Param()
			case "datetime":
				errs[field] = "Format " + field + " tidak valid, gunakan format YYYY-MM-DD"
			default:
				errs[field] = "Field " + field + " tidak valid"
			}
		}
		return gin.H{"errors": errs}
	}
	return gin.H{"message": err.Error()}
}

// GetFinance godoc
// @Summary      Ambil semua data finance
// @Tags         Finance
// @Produce      json
// @Success      200  {array}   models.Finance
// @Router       /finance [get]
func GetFinance(c *gin.Context) {
	var finances []models.Finance

	if err := config.DB.Find(&finances).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil data"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":  finances,
		"total": len(finances),
	})
}

// GetFinanceByID godoc
// @Summary      Ambil data finance berdasarkan ID
// @Tags         Finance
// @Produce      json
// @Param        id   path      int  true  "Finance ID"
// @Success      200  {object}  models.Finance
// @Failure      404  {object}  map[string]string
// @Router       /finance/{id} [get]
func GetFinanceByID(c *gin.Context) {
	var finance models.Finance

	if err := config.DB.First(&finance, c.Param("id")).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": "Data tidak ditemukan"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil data"})
		}
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": finance})
}

// CreateFinance godoc
// @Summary      Tambah data finance baru
// @Tags         Finance
// @Accept       json
// @Produce      json
// @Param        body  body      FinanceRequest  true  "Data Finance"
// @Success      201   {object}  models.Finance
// @Failure      400   {object}  map[string]interface{}
// @Router       /finance [post]
func CreateFinance(c *gin.Context) {
	var req FinanceRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, validationErrors(err))
		return
	}

	finance := models.Finance{
		Name:    req.Name,
		Nominal: req.Nominal,
		Type:    req.Type,
	}

	// Parse tanggal
	if t, err := parseDate(req.Date); err == nil {
		finance.Date = t
	}

	if err := config.DB.Create(&finance).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menyimpan data"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Data berhasil ditambahkan",
		"data":    finance,
	})
}

// UpdateFinance godoc
// @Summary      Perbarui data finance berdasarkan ID
// @Tags         Finance
// @Accept       json
// @Produce      json
// @Param        id    path      int             true  "Finance ID"
// @Param        body  body      FinanceRequest  true  "Data Finance"
// @Success      200   {object}  models.Finance
// @Failure      400   {object}  map[string]interface{}
// @Failure      404   {object}  map[string]string
// @Router       /finance/{id} [put]
func UpdateFinance(c *gin.Context) {
	var finance models.Finance

	if err := config.DB.First(&finance, c.Param("id")).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": "Data tidak ditemukan"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil data"})
		}
		return
	}

	var req FinanceRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, validationErrors(err))
		return
	}

	updates := models.Finance{
		Name:    req.Name,
		Nominal: req.Nominal,
		Type:    req.Type,
	}

	if t, err := parseDate(req.Date); err == nil {
		updates.Date = t
	}

	if err := config.DB.Model(&finance).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal memperbarui data"})
		return
	}

	// Refresh data terbaru
	config.DB.First(&finance, finance.ID)

	c.JSON(http.StatusOK, gin.H{
		"message": "Data berhasil diperbarui",
		"data":    finance,
	})
}

// DeleteFinance godoc
// @Summary      Hapus data finance berdasarkan ID
// @Tags         Finance
// @Produce      json
// @Param        id   path      int  true  "Finance ID"
// @Success      200  {object}  map[string]string
// @Failure      404  {object}  map[string]string
// @Router       /finance/{id} [delete]
func DeleteFinance(c *gin.Context) {
	var finance models.Finance

	if err := config.DB.First(&finance, c.Param("id")).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"message": "Data tidak ditemukan"})
		} else {
			c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal mengambil data"})
		}
		return
	}

	if err := config.DB.Delete(&finance).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Gagal menghapus data"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Data berhasil dihapus"})
}

// parseDate mem-parse string tanggal format "YYYY-MM-DD" menjadi time.Time
func parseDate(s string) (time.Time, error) {
	return time.Parse("2006-01-02", s)
}
