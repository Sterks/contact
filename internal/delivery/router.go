package delivery

import (
	"contact/internal/config"

	"github.com/gin-gonic/gin"
)

func (h *Handler) initAPI(router *gin.Engine, cfg *config.Config) {
	// Добавляем глобальные middleware
	router.Use(LoggingMiddleware())
	router.Use(RecoveryMiddleware())
	router.Use(CORSMiddleware())

	// Добавляем middleware для валидации запросов
	router.Use(QueryValidationMiddleware(cfg))

	router.MaxMultipartMemory = 10 << 20

	// Health check endpoint
	router.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "pong"})
	})

	contacts := router.Group("/contacts")
	{
		contacts.GET("/", h.getAllContacts)
		contacts.GET("/query", h.getContactsWithQuery)
		contacts.POST("/", h.createContact)
		contacts.GET("/:id", h.getContactById)
		contacts.PUT("/:id", h.updateContact)
		contacts.DELETE("/:id", h.deleteContact)
	}
}
