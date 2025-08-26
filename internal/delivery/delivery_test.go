package delivery

import (
	"bytes"
	"contact/internal/domain"
	"contact/internal/service"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockContactService - мок для сервиса контактов
type MockContactService struct {
	mock.Mock
}

func (m *MockContactService) GetAllContacts() ([]domain.Contact, error) {
	args := m.Called()
	return args.Get(0).([]domain.Contact), args.Error(1)
}

func (m *MockContactService) CreateContact(contact domain.Contact) error {
	args := m.Called(contact)
	return args.Error(0)
}

func (m *MockContactService) GetContactById(id string) (*domain.Contact, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Contact), args.Error(1)
}

func (m *MockContactService) UpdateContact(id string, contact domain.Contact) error {
	args := m.Called(id, contact)
	return args.Error(0)
}

func (m *MockContactService) DeleteContact(id string) error {
	args := m.Called(id)
	return args.Error(0)
}

func (m *MockContactService) GetContactsWithQuery(options *domain.QueryOptions) (interface{}, error) {
	args := m.Called(options)
	return args.Get(0), args.Error(1)
}

func setupTestRouter() (*gin.Engine, *MockContactService) {
	gin.SetMode(gin.TestMode)
	mockService := new(MockContactService)

	services := &service.Services{
		IContactService: mockService,
	}

	handler := NewHandler(services)
	router := gin.New()

	// Настраиваем роуты для тестов
	router.GET("/contacts", handler.getAllContacts)
	router.POST("/contacts", handler.createContact)
	router.GET("/contacts/:id", handler.getContactById)
	router.PUT("/contacts/:id", handler.updateContact)
	router.DELETE("/contacts/:id", handler.deleteContact)

	return router, mockService
}

func TestHandler_GetAllContacts(t *testing.T) {
	tests := []struct {
		name           string
		setupMock      func(*MockContactService)
		expectedStatus int
		expectedBody   string
	}{
		{
			name: "Success",
			setupMock: func(mockService *MockContactService) {
				expectedContacts := []domain.Contact{
					{ID: "1", Name: "John", Email: "john@example.com", Phone: "123456789"},
					{ID: "2", Name: "Jane", Email: "jane@example.com", Phone: "987654321"},
				}
				mockService.On("GetAllContacts").Return(expectedContacts, nil)
			},
			expectedStatus: http.StatusOK,
			expectedBody:   `[{"id":"1","name":"John","email":"john@example.com","phone":"123456789","created_at":"0001-01-01T00:00:00Z","updated_at":"0001-01-01T00:00:00Z"},{"id":"2","name":"Jane","email":"jane@example.com","phone":"987654321","created_at":"0001-01-01T00:00:00Z","updated_at":"0001-01-01T00:00:00Z"}]`,
		},
		{
			name: "Service Error",
			setupMock: func(mockService *MockContactService) {
				mockService.On("GetAllContacts").Return([]domain.Contact{}, errors.New("database error"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   `{"error":"database error"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router, mockService := setupTestRouter()
			tt.setupMock(mockService)

			w := httptest.NewRecorder()
			req, _ := http.NewRequest("GET", "/contacts", nil)
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			assert.JSONEq(t, tt.expectedBody, w.Body.String())
			mockService.AssertExpectations(t)
		})
	}
}

func TestHandler_CreateContact(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    string
		setupMock      func(*MockContactService)
		expectedStatus int
		expectedBody   string
	}{
		{
			name:        "Success",
			requestBody: `{"name":"John","email":"john@example.com","phone":"123456789"}`,
			setupMock: func(mockService *MockContactService) {
				expectedContact := domain.Contact{
					Name:  "John",
					Email: "john@example.com",
					Phone: "123456789",
				}
				mockService.On("CreateContact", expectedContact).Return(nil)
			},
			expectedStatus: http.StatusCreated,
			expectedBody:   `{"id":"","name":"John","email":"john@example.com","phone":"123456789","created_at":"0001-01-01T00:00:00Z","updated_at":"0001-01-01T00:00:00Z"}`,
		},
		{
			name:           "Invalid JSON",
			requestBody:    `{"name":"John","email":"invalid-json"`,
			setupMock:      func(mockService *MockContactService) {},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"error":"unexpected EOF"}`,
		},
		{
			name:        "Service Error",
			requestBody: `{"name":"John","email":"john@example.com","phone":"123456789"}`,
			setupMock: func(mockService *MockContactService) {
				expectedContact := domain.Contact{
					Name:  "John",
					Email: "john@example.com",
					Phone: "123456789",
				}
				mockService.On("CreateContact", expectedContact).Return(errors.New("database error"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   `{"error":"database error"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router, mockService := setupTestRouter()
			tt.setupMock(mockService)

			w := httptest.NewRecorder()
			req, _ := http.NewRequest("POST", "/contacts", bytes.NewBufferString(tt.requestBody))
			req.Header.Set("Content-Type", "application/json")
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			assert.JSONEq(t, tt.expectedBody, w.Body.String())
			mockService.AssertExpectations(t)
		})
	}
}

func TestHandler_GetContactById(t *testing.T) {
	tests := []struct {
		name           string
		id             string
		setupMock      func(*MockContactService)
		expectedStatus int
		expectedBody   string
	}{
		{
			name: "Success",
			id:   "1",
			setupMock: func(mockService *MockContactService) {
				expectedContact := &domain.Contact{
					ID:    "1",
					Name:  "John",
					Email: "john@example.com",
					Phone: "123456789",
				}
				mockService.On("GetContactById", "1").Return(expectedContact, nil)
			},
			expectedStatus: http.StatusOK,
			expectedBody:   `{"id":"1","name":"John","email":"john@example.com","phone":"123456789","created_at":"0001-01-01T00:00:00Z","updated_at":"0001-01-01T00:00:00Z"}`,
		},
		{
			name: "Contact Not Found",
			id:   "999",
			setupMock: func(mockService *MockContactService) {
				mockService.On("GetContactById", "999").Return(nil, errors.New("contact not found"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   `{"error":"contact not found"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router, mockService := setupTestRouter()
			tt.setupMock(mockService)

			w := httptest.NewRecorder()
			req, _ := http.NewRequest("GET", "/contacts/"+tt.id, nil)
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			assert.JSONEq(t, tt.expectedBody, w.Body.String())
			mockService.AssertExpectations(t)
		})
	}
}

func TestHandler_UpdateContact(t *testing.T) {
	tests := []struct {
		name           string
		id             string
		requestBody    string
		setupMock      func(*MockContactService)
		expectedStatus int
		expectedBody   string
	}{
		{
			name:        "Success",
			id:          "1",
			requestBody: `{"name":"John Updated","email":"john.updated@example.com","phone":"987654321"}`,
			setupMock: func(mockService *MockContactService) {
				expectedContact := domain.Contact{
					Name:  "John Updated",
					Email: "john.updated@example.com",
					Phone: "987654321",
				}
				mockService.On("UpdateContact", "1", expectedContact).Return(nil)
			},
			expectedStatus: http.StatusOK,
			expectedBody:   `{"id":"","name":"John Updated","email":"john.updated@example.com","phone":"987654321","created_at":"0001-01-01T00:00:00Z","updated_at":"0001-01-01T00:00:00Z"}`,
		},
		{
			name:           "Invalid JSON",
			id:             "1",
			requestBody:    `{"name":"John","email":"invalid-json"`,
			setupMock:      func(mockService *MockContactService) {},
			expectedStatus: http.StatusBadRequest,
			expectedBody:   `{"error":"unexpected EOF"}`,
		},
		{
			name:        "Contact Not Found",
			id:          "999",
			requestBody: `{"name":"John Updated","email":"john.updated@example.com","phone":"987654321"}`,
			setupMock: func(mockService *MockContactService) {
				expectedContact := domain.Contact{
					Name:  "John Updated",
					Email: "john.updated@example.com",
					Phone: "987654321",
				}
				mockService.On("UpdateContact", "999", expectedContact).Return(errors.New("contact not found"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   `{"error":"contact not found"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router, mockService := setupTestRouter()
			tt.setupMock(mockService)

			w := httptest.NewRecorder()
			req, _ := http.NewRequest("PUT", "/contacts/"+tt.id, bytes.NewBufferString(tt.requestBody))
			req.Header.Set("Content-Type", "application/json")
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			assert.JSONEq(t, tt.expectedBody, w.Body.String())
			mockService.AssertExpectations(t)
		})
	}
}

func TestHandler_DeleteContact(t *testing.T) {
	tests := []struct {
		name           string
		id             string
		setupMock      func(*MockContactService)
		expectedStatus int
		expectedBody   string
	}{
		{
			name: "Success",
			id:   "1",
			setupMock: func(mockService *MockContactService) {
				mockService.On("DeleteContact", "1").Return(nil)
			},
			expectedStatus: http.StatusNoContent,
			expectedBody:   "",
		},
		{
			name: "Contact Not Found",
			id:   "999",
			setupMock: func(mockService *MockContactService) {
				mockService.On("DeleteContact", "999").Return(errors.New("contact not found"))
			},
			expectedStatus: http.StatusInternalServerError,
			expectedBody:   `{"error":"contact not found"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router, mockService := setupTestRouter()
			tt.setupMock(mockService)

			w := httptest.NewRecorder()
			req, _ := http.NewRequest("DELETE", "/contacts/"+tt.id, nil)
			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			assert.Equal(t, tt.expectedBody, w.Body.String())
			mockService.AssertExpectations(t)
		})
	}
}
