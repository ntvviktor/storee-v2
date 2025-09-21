package identity

import "context"

type UserRepository interface {
	CreateUser(ctx context.Context, user *User) (string, error)
	GetUserByUsername(ctx context.Context, username string) (string, error)
	GetUserByAuthenticCredentials(ctx context.Context, username string, encryptedPassword string) (*User, error)
	UpdateUser(ctx context.Context, user *User) error
	DeleteUser(ctx context.Context, userId string) error
}
