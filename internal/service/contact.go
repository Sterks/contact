package service

import (
	"contact/internal/domain"
	"contact/internal/repository"
)

type ContactService struct {
	repo         repository.IContactRepository
	queryService *QueryService
}

func NewContactService(repo *repository.Repositories) *ContactService {
	return &ContactService{
		repo:         repo,
		queryService: NewQueryService(),
	}
}

func (s *ContactService) GetAllContacts() ([]domain.Contact, error) {
	return s.repo.GetAllContacts()
}

// GetContactsWithQuery возвращает контакты с применением динамических параметров запроса
func (s *ContactService) GetContactsWithQuery(options *domain.QueryOptions) (interface{}, error) {
	contacts, err := s.repo.GetAllContacts()
	if err != nil {
		return nil, err
	}

	return s.queryService.ApplyQuery(contacts, options)
}
func (s *ContactService) CreateContact(contact domain.Contact) error {
	return s.repo.CreateContact(contact)
}
func (s *ContactService) GetContactById(id string) (*domain.Contact, error) {
	return s.repo.GetContactById(id)
}
func (s *ContactService) UpdateContact(id string, contact domain.Contact) error {
	return s.repo.UpdateContact(id, contact)
}
func (s *ContactService) DeleteContact(id string) error {
	return s.repo.DeleteContact(id)
}
