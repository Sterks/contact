package domain

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestContact_JSONMarshal(t *testing.T) {
	contact := Contact{
		ID:    "1",
		Name:  "John Doe",
		Email: "john@example.com",
		Phone: "123456789",
	}

	jsonData, err := json.Marshal(contact)
	assert.NoError(t, err)

	expectedJSON := `{"id":"1","name":"John Doe","email":"john@example.com","phone":"123456789"}`
	assert.Equal(t, expectedJSON, string(jsonData))
}

func TestContact_JSONUnmarshal(t *testing.T) {
	jsonData := `{"id":"2","name":"Jane Doe","email":"jane@example.com","phone":"987654321"}`

	var contact Contact
	err := json.Unmarshal([]byte(jsonData), &contact)
	assert.NoError(t, err)

	expectedContact := Contact{
		ID:    "2",
		Name:  "Jane Doe",
		Email: "jane@example.com",
		Phone: "987654321",
	}

	assert.Equal(t, expectedContact, contact)
}

func TestContact_Validation(t *testing.T) {
	tests := []struct {
		name    string
		contact Contact
		isValid bool
	}{
		{
			name: "Valid Contact",
			contact: Contact{
				ID:    "1",
				Name:  "John Doe",
				Email: "john@example.com",
				Phone: "123456789",
			},
			isValid: true,
		},
		{
			name: "Empty Name",
			contact: Contact{
				ID:    "1",
				Name:  "",
				Email: "john@example.com",
				Phone: "123456789",
			},
			isValid: false,
		},
		{
			name: "Empty Email",
			contact: Contact{
				ID:    "1",
				Name:  "John Doe",
				Email: "",
				Phone: "123456789",
			},
			isValid: false,
		},
		{
			name: "Empty Phone",
			contact: Contact{
				ID:    "1",
				Name:  "John Doe",
				Email: "john@example.com",
				Phone: "",
			},
			isValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isValid := tt.contact.Name != "" && tt.contact.Email != "" && tt.contact.Phone != ""
			assert.Equal(t, tt.isValid, isValid)
		})
	}
}

func TestContact_Equality(t *testing.T) {
	contact1 := Contact{
		ID:    "1",
		Name:  "John Doe",
		Email: "john@example.com",
		Phone: "123456789",
	}

	contact2 := Contact{
		ID:    "1",
		Name:  "John Doe",
		Email: "john@example.com",
		Phone: "123456789",
	}

	contact3 := Contact{
		ID:    "2",
		Name:  "Jane Doe",
		Email: "jane@example.com",
		Phone: "987654321",
	}

	assert.Equal(t, contact1, contact2)
	assert.NotEqual(t, contact1, contact3)
} 