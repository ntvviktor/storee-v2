package identity

import (
	"context"
)

type AuthenticationService interface {
	RegisterUser(ctx context.Context, command UserRegister) (string, error)
	AuthenticateUser(ctx context.Context, username string, password string) (*User, error)
}
