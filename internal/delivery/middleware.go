package delivery

import (
	"net/http"
	"strconv"

	"contact/internal/config"

	"github.com/gin-gonic/gin"
)

// QueryValidationMiddleware проверяет ограничения OData-подобных запросов
func QueryValidationMiddleware(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Проверяем только для эндпоинтов с запросами
		if c.Request.URL.Path == "/contacts/query" ||
			(c.Request.URL.Path == "/contacts/" && c.Request.Method == "GET") {

			limits := cfg.GetQueryLimits()

			// Валидируем $top
			if top := c.Query("$top"); top != "" {
				if topInt, err := strconv.Atoi(top); err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid $top parameter"})
					c.Abort()
					return
				} else if topInt > limits.MaxTop {
					c.JSON(http.StatusBadRequest, gin.H{
						"error":    "Top parameter exceeds maximum limit",
						"max_top":  limits.MaxTop,
						"provided": topInt,
					})
					c.Abort()
					return
				}
			}

			// Валидируем $skip
			if skip := c.Query("$skip"); skip != "" {
				if skipInt, err := strconv.Atoi(skip); err != nil {
					c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid $skip parameter"})
					c.Abort()
					return
				} else if skipInt > limits.MaxSkip {
					c.JSON(http.StatusBadRequest, gin.H{
						"error":    "Skip parameter exceeds maximum limit",
						"max_skip": limits.MaxSkip,
						"provided": skipInt,
					})
					c.Abort()
					return
				}
			}

			// Валидируем $filter
			if filter := c.Query("$filter"); filter != "" {
				if len(filter) > limits.MaxFilterLen {
					c.JSON(http.StatusBadRequest, gin.H{
						"error":          "Filter parameter exceeds maximum length",
						"max_filter_len": limits.MaxFilterLen,
						"provided_len":   len(filter),
					})
					c.Abort()
					return
				}
			}

			// Валидируем $orderby
			if orderBy := c.Query("$orderby"); orderBy != "" {
				if len(orderBy) > limits.MaxOrderByLen {
					c.JSON(http.StatusBadRequest, gin.H{
						"error":            "OrderBy parameter exceeds maximum length",
						"max_order_by_len": limits.MaxOrderByLen,
						"provided_len":     len(orderBy),
					})
					c.Abort()
					return
				}
			}

			// Валидируем $select
			if selectParam := c.Query("$select"); selectParam != "" {
				if len(selectParam) > limits.MaxSelectLen {
					c.JSON(http.StatusBadRequest, gin.H{
						"error":          "Select parameter exceeds maximum length",
						"max_select_len": limits.MaxSelectLen,
						"provided_len":   len(selectParam),
					})
					c.Abort()
					return
				}
			}

			// Валидируем $search
			if search := c.Query("$search"); search != "" {
				if len(search) > limits.MaxSearchLen {
					c.JSON(http.StatusBadRequest, gin.H{
						"error":          "Search parameter exceeds maximum length",
						"max_search_len": limits.MaxSearchLen,
						"provided_len":   len(search),
					})
					c.Abort()
					return
				}
			}
		}

		c.Next()
	}
}

// RateLimitMiddleware базовый middleware для ограничения частоты запросов
func RateLimitMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// Здесь можно добавить логику rate limiting
		// Например, используя Redis или in-memory счетчики
		c.Next()
	}
}

// LoggingMiddleware логирует информацию о запросах
func LoggingMiddleware() gin.HandlerFunc {
	return gin.Logger()
}

// RecoveryMiddleware восстанавливает после паники
func RecoveryMiddleware() gin.HandlerFunc {
	return gin.Recovery()
}

// CORSMiddleware настраивает CORS
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
