package routes

import (
	"finance-api/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {

	api := r.Group("/api")

	{
		api.POST("/verify-pin", controllers.VerifyPin)

		api.GET("/finance", controllers.GetFinance)

		api.GET("/finance/:id", controllers.GetFinanceByID)

		api.POST("/finance", controllers.CreateFinance)

		api.PUT("/finance/:id", controllers.UpdateFinance)

		api.DELETE("/finance/:id", controllers.DeleteFinance)

		// ── INVOICE ──
		api.GET("/invoices", controllers.GetInvoices)
		api.GET("/invoices/:id", controllers.GetInvoiceByID)
		api.POST("/invoices", controllers.CreateInvoice)
		api.PUT("/invoices/:id", controllers.UpdateInvoice)
		api.DELETE("/invoices/:id", controllers.DeleteInvoice)
	}
}
