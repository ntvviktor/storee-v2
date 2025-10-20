package identity

import "context"

type UserSearchRepository interface {
	UserExists(ctx context.Context, username string) (bool, error)
	IndexUser(ctx context.Context, userID string, user *User) error
	SearchUserByUsername(ctx context.Context, username string) (*User, error)
	DeleteUser(ctx context.Context, userID string) error
}
