package entities

import (
	"fmt"
	"time"
)

type User struct {
	ID        int64
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewUser(name string) (User, error) {
	if name == "" {
		return User{}, fmt.Errorf("parameter name is required")
	}

	return User{
		Name:      name,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}, nil
}

func (u *User) UpdateName(name string) {
	u.Name = name
	u.UpdatedAt = time.Now()
}
