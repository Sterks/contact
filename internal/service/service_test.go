package service

import (
	"contact/internal/domain"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockContactRepository - мок для репозитория
type MockContactRepository struct {
	mock.Mock
}

func (m *MockContactRepository) GetAllContacts() ([]domain.Contact, error) {
	args := m.Called()
	return args.Get(0).([]domain.Contact), args.Error(1)
}

func (m *MockContactRepository) CreateContact(contact domain.Contact) error {
	args := m.Called(contact)
	return args.Error(0)
}

func (m *MockContactRepository) GetContactById(id string) (*domain.Contact, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Contact), args.Error(1)
}

func (m *MockContactRepository) UpdateContact(id string, contact domain.Contact) error {
	args := m.Called(id, contact)
	return args.Error(0)
}

func (m *MockContactRepository) DeleteContact(id string) error {
	args := m.Called(id)
	return args.Error(0)
}

func TestContactService_GetAllContacts(t *testing.T) {
	tests := []struct {
		name           string
		setupMock      func(*MockContactRepository)
		expectedResult []domain.Contact
		expectedError  error
	}{
		{
			name: "Success",
			setupMock: func(mockRepo *MockContactRepository) {
				expectedContacts := []domain.Contact{
					{ID: "1", Name: "John", Email: "john@example.com", Phone: "123456789"},
					{ID: "2", Name: "Jane", Email: "jane@example.com", Phone: "987654321"},
				}
				mockRepo.On("GetAllContacts").Return(expectedContacts, nil)
			},
			expectedResult: []domain.Contact{
				{ID: "1", Name: "John", Email: "john@example.com", Phone: "123456789"},
				{ID: "2", Name: "Jane", Email: "jane@example.com", Phone: "987654321"},
			},
			expectedError: nil,
		},
		{
			name: "Repository Error",
			setupMock: func(mockRepo *MockContactRepository) {
				mockRepo.On("GetAllContacts").Return([]domain.Contact{}, errors.New("database error"))
			},
			expectedResult: []domain.Contact{},
			expectedError:  errors.New("database error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockContactRepository)
			tt.setupMock(mockRepo)

			service := &ContactService{repo: mockRepo}
			result, err := service.GetAllContacts()

			assert.Equal(t, tt.expectedResult, result)
			if tt.expectedError != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedError.Error(), err.Error())
			} else {
				assert.NoError(t, err)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestContactService_CreateContact(t *testing.T) {
	tests := []struct {
		name          string
		contact       domain.Contact
		setupMock     func(*MockContactRepository)
		expectedError error
	}{
		{
			name: "Success",
			contact: domain.Contact{
				Name:  "John",
				Email: "john@example.com",
				Phone: "123456789",
			},
			setupMock: func(mockRepo *MockContactRepository) {
				mockRepo.On("CreateContact", mock.AnythingOfType("domain.Contact")).Return(nil)
			},
			expectedError: nil,
		},
		{
			name: "Repository Error",
			contact: domain.Contact{
				Name:  "John",
				Email: "john@example.com",
				Phone: "123456789",
			},
			setupMock: func(mockRepo *MockContactRepository) {
				mockRepo.On("CreateContact", mock.AnythingOfType("domain.Contact")).Return(errors.New("database error"))
			},
			expectedError: errors.New("database error"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockContactRepository)
			tt.setupMock(mockRepo)

			service := &ContactService{repo: mockRepo}
			err := service.CreateContact(tt.contact)

			if tt.expectedError != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedError.Error(), err.Error())
			} else {
				assert.NoError(t, err)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestContactService_GetContactById(t *testing.T) {
	tests := []struct {
		name           string
		id             string
		setupMock      func(*MockContactRepository)
		expectedResult *domain.Contact
		expectedError  error
	}{
		{
			name: "Success",
			id:   "1",
			setupMock: func(mockRepo *MockContactRepository) {
				expectedContact := &domain.Contact{
					ID:    "1",
					Name:  "John",
					Email: "john@example.com",
					Phone: "123456789",
				}
				mockRepo.On("GetContactById", "1").Return(expectedContact, nil)
			},
			expectedResult: &domain.Contact{
				ID:    "1",
				Name:  "John",
				Email: "john@example.com",
				Phone: "123456789",
			},
			expectedError: nil,
		},
		{
			name: "Contact Not Found",
			id:   "999",
			setupMock: func(mockRepo *MockContactRepository) {
				mockRepo.On("GetContactById", "999").Return(nil, errors.New("contact not found"))
			},
			expectedResult: nil,
			expectedError:  errors.New("contact not found"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockContactRepository)
			tt.setupMock(mockRepo)

			service := &ContactService{repo: mockRepo}
			result, err := service.GetContactById(tt.id)

			assert.Equal(t, tt.expectedResult, result)
			if tt.expectedError != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedError.Error(), err.Error())
			} else {
				assert.NoError(t, err)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestContactService_UpdateContact(t *testing.T) {
	tests := []struct {
		name          string
		id            string
		contact       domain.Contact
		setupMock     func(*MockContactRepository)
		expectedError error
	}{
		{
			name: "Success",
			id:   "1",
			contact: domain.Contact{
				Name:  "John Updated",
				Email: "john.updated@example.com",
				Phone: "987654321",
			},
			setupMock: func(mockRepo *MockContactRepository) {
				mockRepo.On("UpdateContact", "1", mock.AnythingOfType("domain.Contact")).Return(nil)
			},
			expectedError: nil,
		},
		{
			name: "Contact Not Found",
			id:   "999",
			contact: domain.Contact{
				Name:  "John Updated",
				Email: "john.updated@example.com",
				Phone: "987654321",
			},
			setupMock: func(mockRepo *MockContactRepository) {
				mockRepo.On("UpdateContact", "999", mock.AnythingOfType("domain.Contact")).Return(errors.New("contact not found"))
			},
			expectedError: errors.New("contact not found"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockContactRepository)
			tt.setupMock(mockRepo)

			service := &ContactService{repo: mockRepo}
			err := service.UpdateContact(tt.id, tt.contact)

			if tt.expectedError != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedError.Error(), err.Error())
			} else {
				assert.NoError(t, err)
			}

			mockRepo.AssertExpectations(t)
		})
	}
}

func TestContactService_DeleteContact(t *testing.T) {
	tests := []struct {
		name          string
		id            string
		setupMock     func(*MockContactRepository)
		expectedError error
	}{
		{
			name: "Success",
			id:   "1",
			setupMock: func(mockRepo *MockContactRepository) {
				mockRepo.On("DeleteContact", "1").Return(nil)
			},
			expectedError: nil,
		},
		{
			name: "Contact Not Found",
			id:   "999",
			setupMock: func(mockRepo *MockContactRepository) {
				mockRepo.On("DeleteContact", "999").Return(errors.New("contact not found"))
			},
			expectedError: errors.New("contact not found"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockRepo := new(MockContactRepository)
			tt.setupMock(mockRepo)

			service := &ContactService{repo: mockRepo}
			err := service.DeleteContact(tt.id)

			if tt.expectedError != nil {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedError.Error(), err.Error())
			} else {
				assert.NoError(t, err)
			}

			mockRepo.AssertExpectations(t)
		})
	}
} 