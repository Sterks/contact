package repository

import (
	"contact/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type IContactRepository interface {
	GetAllContacts() ([]domain.Contact, error)
	CreateContact(contact domain.Contact) error
	GetContactById(id string) (*domain.Contact, error)
	UpdateContact(id string, contact domain.Contact) error
	DeleteContact(id string) error
}

type Repositories struct {
	IContactRepository
}

func NewRepository(db *pgxpool.Pool) *Repositories {
	return &Repositories{
		IContactRepository: NewContactRepository(db),
	}
}
