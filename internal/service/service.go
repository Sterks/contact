package service

import (
	"contact/internal/domain"
	"contact/internal/repository"
)

type IContactService interface {
	GetAllContacts() ([]domain.Contact, error)
	GetContactsWithQuery(options *domain.QueryOptions) (interface{}, error)
	CreateContact(contact domain.Contact) error
	GetContactById(id string) (*domain.Contact, error)
	UpdateContact(id string, contact domain.Contact) error
	DeleteContact(id string) error
}

type Services struct {
	IContactService
}

func NewServices(repo *repository.Repositories) *Services {
	return &Services{
		IContactService: NewContactService(repo),
	}
}
