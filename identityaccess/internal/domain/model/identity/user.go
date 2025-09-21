package identity

import (
	"fmt"
	"time"
)

type User struct {
	Username string
	Password string
	UserInfo UserInfo
	Managed  Managed
}

type UserRegister struct {
	Username    string
	Password    string
	FirstName   string
	LastName    string
	Email       string
	PhoneNumber string
}

type UserInfo struct {
	Name        FullName
	Email       string
	PhoneNumber string
}

// value objects
type FullName struct {
	FirstName string
	LastName  string
}

type Managed struct {
	Enabled   bool
	StartDate *time.Time
	EndDate   *time.Time
}

func NewUser(
	username string,
	password string,
	userInfo UserInfo,
	managed Managed,
) *User {
	return &User{
		Username: username,
		Password: password,
		UserInfo: userInfo,
		Managed:  managed,
	}
}

func (u *User) IsEnabled() bool {
	return u.Managed.IsManagedEnabled()
}

// value object
type UserDescriptor struct {
	Username string
	Email    string
}

func NewUserDescriptor(username, email string) *UserDescriptor {
	return &UserDescriptor{
		Username: username,
		Email:    email,
	}
}

func (u *User) UserDescriptor() *UserDescriptor {
	return NewUserDescriptor(
		u.Username,
		u.UserInfo.Email,
	)
}

func (u *User) GetUsername() string {
	return u.Username
}

func NewManaged(enabled bool, startDate, endDate *time.Time) Managed {
	return Managed{
		Enabled:   enabled,
		StartDate: startDate,
		EndDate:   endDate,
	}
}

func (e Managed) IsManagedEnabled() bool {
	if !e.Enabled {
		return false
	}

	now := time.Now()

	if e.StartDate != nil && now.Before(*e.StartDate) {
		return false
	}

	if e.EndDate != nil && now.After(*e.EndDate) {
		return false
	}

	return true
}

func (fullName *FullName) GetFullName() string {
	return fmt.Sprint(fullName.FirstName, " ", fullName.LastName)
}
