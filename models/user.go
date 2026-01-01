package models

import (
	"errors"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"-"` // Don't include password in JSON
}

// HashPassword hashes the user's password
func (u *User) HashPassword() error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.Password = string(hashedPassword)
	return nil
}

// CheckPassword verifies the user's password
func (u *User) CheckPassword(password string) error {
	return bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))
}

type AuthService struct {
	users []User
}

func NewAuthService() *AuthService {
	return &AuthService{
		users: make([]User, 0),
	}
}

// Register creates a new user
func (a *AuthService) Register(username, email, password string) (*User, error) {
	// Check if user already exists
	for _, user := range a.users {
		if user.Username == username || user.Email == email {
			return nil, errors.New("username or email already exists")
		}
	}

	user := User{
		ID:       len(a.users) + 1,
		Username: username,
		Email:    email,
		Password: password,
	}

	if err := user.HashPassword(); err != nil {
		return nil, err
	}

	a.users = append(a.users, user)
	return &user, nil
}

// Login authenticates a user
func (a *AuthService) Login(username, password string) (*User, error) {
	for _, user := range a.users {
		if user.Username == username {
			if err := user.CheckPassword(password); err == nil {
				return &user, nil
			}
			return nil, errors.New("invalid credentials")
		}
	}
	return nil, errors.New("user not found")
}

// GetUserByID finds a user by ID
func (a *AuthService) GetUserByID(id int) (*User, error) {
	for _, user := range a.users {
		if user.ID == id {
			return &user, nil
		}
	}
	return nil, errors.New("user not found")
}
