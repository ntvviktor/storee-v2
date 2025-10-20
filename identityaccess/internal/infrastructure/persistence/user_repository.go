package persistence

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"
	"storee.com/e-commerce/internal/domain/model/identity"
	"storee.com/e-commerce/internal/pkg/database"
)

type UserRepository struct {
	tableName string
	db        database.Database
}

func NewUserRepository(tableName string, db database.Database) identity.UserRepository {
	return &UserRepository{
		tableName: tableName,
		db:        db,
	}
}

func (ur *UserRepository) CreateUser(ctx context.Context, user *identity.User) (string, error) {
	userId := uuid.New().String()

	query := fmt.Sprintf(`
		INSERT INTO %s (
			user_id, username, password,
			first_name, last_name, email, phone_number,
			enabled, start_date, end_date, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())
	`, ur.tableName)

	var startDate, endDate interface{}
	if user.Managed.StartDate != nil {
		startDate = user.Managed.StartDate
	}
	if user.Managed.EndDate != nil {
		endDate = user.Managed.EndDate
	}

	_, err := ur.db.ExecContext(
		ctx,
		query,
		userId,
		user.Username,
		user.Password,
		user.UserInfo.Name.FirstName,
		user.UserInfo.Name.LastName,
		user.UserInfo.Email,
		user.UserInfo.PhoneNumber,
		user.Managed.Enabled,
		startDate,
		endDate,
	)

	if err != nil {
		log.Errorf("failed to create user: %v", err)
		return "", fmt.Errorf("failed to create user: %w", err)
	}

	return userId, nil
}

func (ur *UserRepository) CreateUserWithTx(ctx context.Context, tx *sql.Tx, user *identity.User) (string, error) {
	userId := uuid.New().String()

	query := fmt.Sprintf(`
		INSERT INTO %s (
			user_id, username, password,
			first_name, last_name, email, phone_number,
			enabled, start_date, end_date, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())
	`, ur.tableName)

	var startDate, endDate interface{}
	if user.Managed.StartDate != nil {
		startDate = user.Managed.StartDate
	}
	if user.Managed.EndDate != nil {
		endDate = user.Managed.EndDate
	}

	_, err := tx.ExecContext(
		ctx,
		query,
		userId,
		user.Username,
		user.Password,
		user.UserInfo.Name.FirstName,
		user.UserInfo.Name.LastName,
		user.UserInfo.Email,
		user.UserInfo.PhoneNumber,
		user.Managed.Enabled,
		startDate,
		endDate,
	)

	if err != nil {
		log.Errorf("failed to create user with transaction: %v", err)
		return "", fmt.Errorf("failed to create user with transaction: %w", err)
	}

	return userId, nil
}

func (ur *UserRepository) GetUserByUsername(ctx context.Context, username string) (string, error) {
	query := fmt.Sprintf(`
		SELECT user_id FROM %s WHERE username = ?
	`, ur.tableName)

	var userId string
	err := ur.db.QueryRowContext(ctx, query, username).Scan(&userId)

	if err != nil {
		if err == sql.ErrNoRows {
			return "", nil // User not found, return empty string
		}
		log.Errorf("failed to get user by username: %v", err)
		return "", fmt.Errorf("failed to get user by username: %w", err)
	}

	return userId, nil
}

func (ur *UserRepository) GetUserByAuthenticCredentials(ctx context.Context, username string, encryptedPassword string) (*identity.User, error) {
	query := fmt.Sprintf(`
		SELECT
			username, password,
			first_name, last_name, email, phone_number,
			enabled, start_date, end_date
		FROM %s
		WHERE username = ? AND password = ?
	`, ur.tableName)

	var user identity.User
	var firstName, lastName, email, phoneNumber string
	var enabled bool
	var startDate, endDate sql.NullTime

	err := ur.db.QueryRowContext(ctx, query, username, encryptedPassword).Scan(
		&user.Username,
		&user.Password,
		&firstName,
		&lastName,
		&email,
		&phoneNumber,
		&enabled,
		&startDate,
		&endDate,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // User not found
		}
		log.Errorf("failed to get user by credentials: %v", err)
		return nil, fmt.Errorf("failed to get user by credentials: %w", err)
	}

	user.UserInfo = identity.UserInfo{
		Name: identity.FullName{
			FirstName: firstName,
			LastName:  lastName,
		},
		Email:       email,
		PhoneNumber: phoneNumber,
	}

	var startDatePtr, endDatePtr *time.Time
	if startDate.Valid {
		startDatePtr = &startDate.Time
	}
	if endDate.Valid {
		endDatePtr = &endDate.Time
	}

	user.Managed = identity.NewManaged(enabled, startDatePtr, endDatePtr)

	return &user, nil
}

func (ur *UserRepository) UpdateUser(ctx context.Context, user *identity.User) error {
	query := fmt.Sprintf(`
		UPDATE %s SET
			password = ?,
			first_name = ?,
			last_name = ?,
			email = ?,
			phone_number = ?,
			enabled = ?,
			start_date = ?,
			end_date = ?,
			updated_at = NOW()
		WHERE username = ?
	`, ur.tableName)

	var startDate, endDate interface{}
	if user.Managed.StartDate != nil {
		startDate = user.Managed.StartDate
	}
	if user.Managed.EndDate != nil {
		endDate = user.Managed.EndDate
	}

	_, err := ur.db.ExecContext(
		ctx,
		query,
		user.Password,
		user.UserInfo.Name.FirstName,
		user.UserInfo.Name.LastName,
		user.UserInfo.Email,
		user.UserInfo.PhoneNumber,
		user.Managed.Enabled,
		startDate,
		endDate,
		user.Username,
	)

	if err != nil {
		log.Errorf("failed to update user: %v", err)
		return fmt.Errorf("failed to update user: %w", err)
	}

	return nil
}

func (ur *UserRepository) DeleteUser(ctx context.Context, userId string) error {
	query := fmt.Sprintf(`
		DELETE FROM %s WHERE user_id = ?
	`, ur.tableName)

	_, err := ur.db.ExecContext(ctx, query, userId)
	if err != nil {
		log.Errorf("failed to delete user: %v", err)
		return fmt.Errorf("failed to delete user: %w", err)
	}

	return nil
}
