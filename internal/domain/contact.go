package domain

import "time"

type Contact struct {
	ID         string    `json:"id" example:"550e8400-e29b-41d4-a716-446655440001" description:"Unique identifier for the contact"`
	Name       string    `json:"name" example:"John Doe" description:"Full name of the contact"`
	Email      string    `json:"email" example:"john.doe@example.com" description:"Email address of the contact"`
	Phone      string    `json:"phone" example:"+1234567890" description:"Phone number of the contact"`
	Age        *int      `json:"age,omitempty" example:"30" description:"Age of the contact"`
	Company    *string   `json:"company,omitempty" example:"Tech Corp" description:"Company where the contact works"`
	Position   *string   `json:"position,omitempty" example:"Software Engineer" description:"Job position of the contact"`
	Department *string   `json:"department,omitempty" example:"Engineering" description:"Department where the contact works"`
	Salary     *float64  `json:"salary,omitempty" example:"75000.00" description:"Salary of the contact"`
	IsActive   *bool     `json:"is_active,omitempty" example:"true" description:"Whether the contact is active"`
	CreatedAt  time.Time `json:"created_at,omitempty" example:"2024-01-01T00:00:00Z" description:"Creation timestamp"`
	UpdatedAt  time.Time `json:"updated_at,omitempty" example:"2024-01-01T00:00:00Z" description:"Last update timestamp"`
}
