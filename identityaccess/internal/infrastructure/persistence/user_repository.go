package persistence

import (
	"context"

	"storee.com/e-commerce/internal/domain/model/identity"
	"storee.com/e-commerce/internal/pkg/database"
)

type UserRepository struct {
	tableName string
	db        database.Database
}

func NewUserRepository(tableName string, db database.Database) *UserRepository {
	return &UserRepository{
		tableName: tableName,
		db:        db,
	}
}

func (userRepo *UserRepository) CreateUser(ctx context.Context, user *identity.User) (string, error) {
	const query = "INSERT INTO %s "
	userRepo.db.ExecContext(ctx, query)
	return "", nil
}
func (userRepo *UserRepository) GetUserByUsername(ctx context.Context, username string) (string, error)
func (userRepo *UserRepository) GetUserByAuthenticCredentials(ctx context.Context, username string, encryptedPassword string) (*identity.User, error)
func (userRepo *UserRepository) UpdateUser(ctx context.Context, user *identity.User) error
func (userRepo *UserRepository) DeleteUser(ctx context.Context, userId string) error
