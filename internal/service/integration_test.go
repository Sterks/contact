package service

import (
	"contact/internal/domain"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestContactService_Integration(t *testing.T) {
	t.Run("Create and Get Contact", func(t *testing.T) {
		mockRepo := new(MockContactRepository)
		service := &ContactService{repo: mockRepo}

		age := 30
		company := "Tech Corp"
		position := "Software Engineer"
		department := "Engineering"
		salary := 75000.00
		isActive := true

		contact := domain.Contact{
			ID:         "550e8400-e29b-41d4-a716-446655440001",
			Name:       "John Doe",
			Email:      "john.doe@example.com",
			Phone:      "+1234567890",
			Age:        &age,
			Company:    &company,
			Position:   &position,
			Department: &department,
			Salary:     &salary,
			IsActive:   &isActive,
		}

		// Создание контакта
		mockRepo.On("CreateContact", contact).Return(nil)
		err := service.CreateContact(contact)
		assert.NoError(t, err)

		// Получение контакта
		mockRepo.On("GetContactById", "550e8400-e29b-41d4-a716-446655440001").Return(&contact, nil)
		retrievedContact, err := service.GetContactById("550e8400-e29b-41d4-a716-446655440001")
		assert.NoError(t, err)
		assert.Equal(t, contact, *retrievedContact)

		mockRepo.AssertExpectations(t)
	})

	t.Run("Update Contact", func(t *testing.T) {
		mockRepo := new(MockContactRepository)
		service := &ContactService{repo: mockRepo}

		age := 31
		company := "Updated Tech Corp"
		position := "Senior Software Engineer"
		department := "Engineering"
		salary := 85000.00
		isActive := true

		updatedContact := domain.Contact{
			ID:         "550e8400-e29b-41d4-a716-446655440001",
			Name:       "John Updated",
			Email:      "john.updated@example.com",
			Phone:      "+9876543210",
			Age:        &age,
			Company:    &company,
			Position:   &position,
			Department: &department,
			Salary:     &salary,
			IsActive:   &isActive,
		}

		mockRepo.On("UpdateContact", "550e8400-e29b-41d4-a716-446655440001", updatedContact).Return(nil)
		err := service.UpdateContact("550e8400-e29b-41d4-a716-446655440001", updatedContact)
		assert.NoError(t, err)

		mockRepo.AssertExpectations(t)
	})

	t.Run("Delete Contact", func(t *testing.T) {
		mockRepo := new(MockContactRepository)
		service := &ContactService{repo: mockRepo}

		mockRepo.On("DeleteContact", "550e8400-e29b-41d4-a716-446655440001").Return(nil)
		err := service.DeleteContact("550e8400-e29b-41d4-a716-446655440001")
		assert.NoError(t, err)

		mockRepo.AssertExpectations(t)
	})

	t.Run("GetAllContacts Integration", func(t *testing.T) {
		mockRepo := new(MockContactRepository)
		service := &ContactService{repo: mockRepo}

		age1 := 30
		company1 := "Tech Corp"
		position1 := "Software Engineer"
		department1 := "Engineering"
		salary1 := 75000.00
		isActive1 := true

		age2 := 28
		company2 := "Design Studio"
		position2 := "UI/UX Designer"
		department2 := "Design"
		salary2 := 65000.00
		isActive2 := true

		expectedContacts := []domain.Contact{
			{
				ID:         "550e8400-e29b-41d4-a716-446655440001",
				Name:       "John Doe",
				Email:      "john.doe@example.com",
				Phone:      "+1234567890",
				Age:        &age1,
				Company:    &company1,
				Position:   &position1,
				Department: &department1,
				Salary:     &salary1,
				IsActive:   &isActive1,
			},
			{
				ID:         "550e8400-e29b-41d4-a716-446655440002",
				Name:       "Jane Smith",
				Email:      "jane.smith@example.com",
				Phone:      "+1234567891",
				Age:        &age2,
				Company:    &company2,
				Position:   &position2,
				Department: &department2,
				Salary:     &salary2,
				IsActive:   &isActive2,
			},
		}

		mockRepo.On("GetAllContacts").Return(expectedContacts, nil)
		contacts, err := service.GetAllContacts()
		assert.NoError(t, err)
		assert.Len(t, contacts, 2)
		assert.Equal(t, expectedContacts, contacts)

		mockRepo.AssertExpectations(t)
	})

	t.Run("GetContactsWithQuery Integration", func(t *testing.T) {
		mockRepo := new(MockContactRepository)
		service := &ContactService{repo: mockRepo}

		age1 := 30
		company1 := "Tech Corp"
		position1 := "Software Engineer"
		department1 := "Engineering"
		salary1 := 75000.00
		isActive1 := true

		age2 := 28
		company2 := "Design Studio"
		position2 := "UI/UX Designer"
		department2 := "Design"
		salary2 := 65000.00
		isActive2 := true

		contacts := []domain.Contact{
			{
				ID:         "550e8400-e29b-41d4-a716-446655440001",
				Name:       "John Doe",
				Email:      "john.doe@example.com",
				Phone:      "+1234567890",
				Age:        &age1,
				Company:    &company1,
				Position:   &position1,
				Department: &department1,
				Salary:     &salary1,
				IsActive:   &isActive1,
			},
			{
				ID:         "550e8400-e29b-41d4-a716-446655440002",
				Name:       "Jane Smith",
				Email:      "jane.smith@example.com",
				Phone:      "+1234567891",
				Age:        &age2,
				Company:    &company2,
				Position:   &position2,
				Department: &department2,
				Salary:     &salary2,
				IsActive:   &isActive2,
			},
		}

		mockRepo.On("GetAllContacts").Return(contacts, nil)

		options := &domain.QueryOptions{
			OrderBy: "name asc",
			Top:     "10",
			Skip:    "0",
		}

		result, err := service.GetContactsWithQuery(options)
		assert.NoError(t, err)
		assert.NotNil(t, result)

		mockRepo.AssertExpectations(t)
	})
}

func TestContactService_ErrorHandling(t *testing.T) {
	t.Run("Repository Error Propagation", func(t *testing.T) {
		mockRepo := new(MockContactRepository)
		service := &ContactService{repo: mockRepo}

		// Тестируем, что ошибки репозитория правильно передаются в сервис
		mockRepo.On("GetAllContacts").Return([]domain.Contact{}, assert.AnError)
		_, err := service.GetAllContacts()
		assert.Error(t, err)

		mockRepo.On("CreateContact", mock.AnythingOfType("domain.Contact")).Return(assert.AnError)
		err = service.CreateContact(domain.Contact{})
		assert.Error(t, err)

		mockRepo.On("GetContactById", "550e8400-e29b-41d4-a716-446655440001").Return(nil, assert.AnError)
		_, err = service.GetContactById("550e8400-e29b-41d4-a716-446655440001")
		assert.Error(t, err)

		mockRepo.On("UpdateContact", "550e8400-e29b-41d4-a716-446655440001", mock.AnythingOfType("domain.Contact")).Return(assert.AnError)
		err = service.UpdateContact("550e8400-e29b-41d4-a716-446655440001", domain.Contact{})
		assert.Error(t, err)

		mockRepo.On("DeleteContact", "550e8400-e29b-41d4-a716-446655440001").Return(assert.AnError)
		err = service.DeleteContact("550e8400-e29b-41d4-a716-446655440001")
		assert.Error(t, err)

		mockRepo.AssertExpectations(t)
	})
}
