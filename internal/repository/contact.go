package repository

import (
	"contact/internal/domain"
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ContactRepository struct {
	db *pgxpool.Pool
}

func NewContactRepository(db *pgxpool.Pool) *ContactRepository {
	return &ContactRepository{db: db}
}

func (r *ContactRepository) GetAllContacts() ([]domain.Contact, error) {
	query := `
		SELECT id, name, email, phone, age, company, position, department, salary, is_active, created_at, updated_at
		FROM contacts
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(context.Background(), query)
	if err != nil {
		return nil, fmt.Errorf("failed to query contacts: %w", err)
	}
	defer rows.Close()

	var contacts []domain.Contact
	for rows.Next() {
		var contact domain.Contact
		err := rows.Scan(
			&contact.ID,
			&contact.Name,
			&contact.Email,
			&contact.Phone,
			&contact.Age,
			&contact.Company,
			&contact.Position,
			&contact.Department,
			&contact.Salary,
			&contact.IsActive,
			&contact.CreatedAt,
			&contact.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan contact: %w", err)
		}
		contacts = append(contacts, contact)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating contacts: %w", err)
	}

	// Возвращаем пустой массив вместо nil
	if contacts == nil {
		contacts = []domain.Contact{}
	}

	return contacts, nil
}

func (r *ContactRepository) CreateContact(contact domain.Contact) error {
	query := `
		INSERT INTO contacts (name, email, phone, age, company, position, department, salary, is_active)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	_, err := r.db.Exec(context.Background(), query,
		contact.Name,
		contact.Email,
		contact.Phone,
		contact.Age,
		contact.Company,
		contact.Position,
		contact.Department,
		contact.Salary,
		contact.IsActive,
	)

	if err != nil {
		return fmt.Errorf("failed to create contact: %w", err)
	}

	return nil
}

func (r *ContactRepository) GetContactById(id string) (*domain.Contact, error) {
	query := `
		SELECT id, name, email, phone, age, company, position, department, salary, is_active, created_at, updated_at
		FROM contacts
		WHERE id = $1
	`

	var contact domain.Contact
	err := r.db.QueryRow(context.Background(), query, id).Scan(
		&contact.ID,
		&contact.Name,
		&contact.Email,
		&contact.Phone,
		&contact.Age,
		&contact.Company,
		&contact.Position,
		&contact.Department,
		&contact.Salary,
		&contact.IsActive,
		&contact.CreatedAt,
		&contact.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get contact: %w", err)
	}

	return &contact, nil
}

func (r *ContactRepository) UpdateContact(id string, contact domain.Contact) error {
	query := `
		UPDATE contacts
		SET name = $1, email = $2, phone = $3, age = $4, company = $5, position = $6, department = $7, salary = $8, is_active = $9, updated_at = NOW()
		WHERE id = $10
	`

	result, err := r.db.Exec(context.Background(), query,
		contact.Name,
		contact.Email,
		contact.Phone,
		contact.Age,
		contact.Company,
		contact.Position,
		contact.Department,
		contact.Salary,
		contact.IsActive,
		id,
	)

	if err != nil {
		return fmt.Errorf("failed to update contact: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("contact not found")
	}

	return nil
}

func (r *ContactRepository) DeleteContact(id string) error {
	query := `DELETE FROM contacts WHERE id = $1`

	result, err := r.db.Exec(context.Background(), query, id)
	if err != nil {
		return fmt.Errorf("failed to delete contact: %w", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("contact not found")
	}

	return nil
}
