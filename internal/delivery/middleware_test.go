package delivery

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"contact/internal/config"

	"github.com/gin-gonic/gin"
)

func setupTestMiddleware() (*gin.Engine, *config.Config) {
	gin.SetMode(gin.TestMode)

	cfg := &config.Config{
		QueryLimits: config.QueryLimits{
			MaxTop:        100,
			MaxSkip:       1000,
			MaxFilterLen:  1000,
			MaxOrderByLen: 200,
			MaxSelectLen:  100,
			MaxSearchLen:  50,
		},
	}

	router := gin.New()
	router.Use(QueryValidationMiddleware(cfg))

	router.GET("/contacts/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	router.GET("/contacts/query", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	return router, cfg
}

func TestQueryValidationMiddleware_ValidTop(t *testing.T) {
	router, _ := setupTestMiddleware()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/contacts/?$top=50", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestQueryValidationMiddleware_InvalidTop(t *testing.T) {
	router, _ := setupTestMiddleware()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/contacts/?$top=150", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestQueryValidationMiddleware_InvalidTopFormat(t *testing.T) {
	router, _ := setupTestMiddleware()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/contacts/?$top=invalid", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestQueryValidationMiddleware_ValidSkip(t *testing.T) {
	router, _ := setupTestMiddleware()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/contacts/?$skip=500", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestQueryValidationMiddleware_InvalidSkip(t *testing.T) {
	router, _ := setupTestMiddleware()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/contacts/?$skip=1500", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestQueryValidationMiddleware_ValidFilter(t *testing.T) {
	router, _ := setupTestMiddleware()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/contacts/?$filter=name eq 'John'", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestQueryValidationMiddleware_InvalidFilter(t *testing.T) {
	router, _ := setupTestMiddleware()

	// Создаем очень длинный фильтр
	longFilter := "name eq 'John' and email eq 'test@example.com' and phone eq '1234567890' and age gt 25 and company eq 'Test Corp' and position eq 'Developer' and department eq 'Engineering' and salary gt 50000 and is_active eq true"
	for i := 0; i < 50; i++ {
		longFilter += " and name ne 'Test" + strconv.Itoa(i) + "'"
	}

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/contacts/?$filter="+longFilter, nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestQueryValidationMiddleware_ValidOrderBy(t *testing.T) {
	router, _ := setupTestMiddleware()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/contacts/?$orderby=name asc,email desc", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestQueryValidationMiddleware_InvalidOrderBy(t *testing.T) {
	router, _ := setupTestMiddleware()

	// Создаем очень длинную сортировку
	longOrderBy := "name asc,email desc,phone asc,age desc,company asc,position desc,department asc,salary desc,is_active asc,created_at desc"
	for i := 0; i < 20; i++ {
		longOrderBy += ",name asc"
	}

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/contacts/?$orderby="+longOrderBy, nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestQueryValidationMiddleware_ValidSelect(t *testing.T) {
	router, _ := setupTestMiddleware()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/contacts/?$select=name,email,phone", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestQueryValidationMiddleware_InvalidSelect(t *testing.T) {
	router, _ := setupTestMiddleware()

	// Создаем очень длинную выборку полей
	longSelect := "name,email,phone,age,company,position,department,salary,is_active,created_at,updated_at"
	for i := 0; i < 50; i++ {
		longSelect += ",field" + strconv.Itoa(i)
	}

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/contacts/?$select="+longSelect, nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestQueryValidationMiddleware_ValidSearch(t *testing.T) {
	router, _ := setupTestMiddleware()

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/contacts/?$search=john", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestQueryValidationMiddleware_InvalidSearch(t *testing.T) {
	router, _ := setupTestMiddleware()

	// Создаем очень длинный поисковый запрос
	longSearch := "john doe email phone company position department salary active created updated"
	for i := 0; i < 20; i++ {
		longSearch += " test"
	}

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("GET", "/contacts/?$search="+longSearch, nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestQueryValidationMiddleware_NonQueryEndpoint(t *testing.T) {
	router, _ := setupTestMiddleware()

	// Добавляем эндпоинт, который не должен проверяться
	router.POST("/contacts/", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "success"})
	})

	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/contacts/", nil)
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}
