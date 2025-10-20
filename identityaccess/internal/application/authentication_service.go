package application

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	log "github.com/sirupsen/logrus"
	"storee.com/e-commerce/internal/domain/model/common"
	"storee.com/e-commerce/internal/domain/model/identity"
	"storee.com/e-commerce/internal/pkg/database"
)

type AuthenticationService interface {
	RegisterUser(ctx context.Context, command *identity.UserRegister) (string, error)
	AuthenticateUser(ctx context.Context, username string, password string) (*identity.User, error)
}

type authenticationService struct {
	userRepository       identity.UserRepository
	userSearchRepository identity.UserSearchRepository
	outboxRepository     identity.OutboxRepository
	encryptionService    identity.EncryptionService
	db                   database.DatabaseWithBeginTx
}

func NewAuthenticationService(
	userRepository identity.UserRepository,
	userSearchRepository identity.UserSearchRepository,
	outboxRepository identity.OutboxRepository,
	encryptionService identity.EncryptionService,
	db database.DatabaseWithBeginTx,
) AuthenticationService {
	return &authenticationService{
		userRepository:       userRepository,
		userSearchRepository: userSearchRepository,
		outboxRepository:     outboxRepository,
		encryptionService:    encryptionService,
		db:                   db,
	}
}

func (as *authenticationService) RegisterUser(ctx context.Context, command *identity.UserRegister) (string, error) {
	if err := as.validateRegistrationCommand(command); err != nil {
		return "", err
	}

	// Step 1: Check if user exists in Elasticsearch (fast lookup)
	exists, err := as.userSearchRepository.UserExists(ctx, command.Username)
	if err != nil {
		log.Warnf("failed to check user existence in Elasticsearch: %v, falling back to MySQL", err)
		existingUser, err := as.userRepository.GetUserByUsername(ctx, command.Username)
		if err != nil {
			return "", fmt.Errorf("failed to check existing user: %w", err)
		}
		if existingUser != "" {
			return "", common.ErrUserAlreadyExists
		}
	} else if exists {
		return "", common.ErrUserAlreadyExists
	}

	// Step 2: Prepare user entity
	encryptedPassword := as.encryptionService.EncryptPassword(command.Password)
	managed := identity.NewManaged(true, nil, nil)
	userInfo := identity.UserInfo{
		Name: identity.FullName{
			FirstName: command.FirstName,
			LastName:  command.LastName,
		},
		Email:       command.Email,
		PhoneNumber: command.PhoneNumber,
	}
	user := identity.NewUser(command.Username, encryptedPassword, userInfo, managed)

	// Step 3: Begin transaction - atomic write to MySQL + outbox
	tx, err := as.db.Begin()
	if err != nil {
		return "", fmt.Errorf("failed to begin transaction: %w", err)
	}

	var userId string
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
	}()

	// Step 4: Create user in MySQL (within transaction)
	userId, err = as.userRepository.CreateUserWithTx(ctx, tx, user)
	if err != nil {
		_ = tx.Rollback()
		return "", fmt.Errorf("failed to create user: %w", err)
	}

	// Step 5: Create domain event payload
	eventPayload := map[string]interface{}{
		"user_id":      userId,
		"username":     user.Username,
		"email":        user.UserInfo.Email,
		"first_name":   user.UserInfo.Name.FirstName,
		"last_name":    user.UserInfo.Name.LastName,
		"phone_number": user.UserInfo.PhoneNumber,
		"enabled":      user.Managed.Enabled,
	}

	payloadBytes, err := json.Marshal(eventPayload)
	if err != nil {
		_ = tx.Rollback()
		return "", fmt.Errorf("failed to marshal event payload: %w", err)
	}

	// Step 6: Save event to outbox (within same transaction)
	event := identity.NewUserCreatedEvent(userId, string(payloadBytes))
	err = as.outboxRepository.SaveEvent(ctx, tx, event)
	if err != nil {
		_ = tx.Rollback()
		return "", fmt.Errorf("failed to save event to outbox: %w", err)
	}

	// Step 7: Commit transaction - both user and event are committed atomically
	if err = tx.Commit(); err != nil {
		return "", fmt.Errorf("failed to commit transaction: %w", err)
	}

	log.Infof("successfully registered user: user_id=%s, username=%s", userId, command.Username)
	return userId, nil
}

func (as *authenticationService) AuthenticateUser(ctx context.Context, username string, password string) (*identity.User, error) {
	if err := as.validateAuthenticationInput(username, password); err != nil {
		return nil, common.ErrInvalidCredentials
	}

	existingUserId, err := as.userRepository.GetUserByUsername(ctx, username)
	if err != nil {
		return nil, fmt.Errorf("failed to check user existence: %w", err)
	}
	if existingUserId == "" {
		return nil, common.ErrUserAlreadyExists
	}

	encryptedPassword := as.encryptionService.EncryptPassword(password)

	user, err := as.userRepository.GetUserByAuthenticCredentials(ctx, username, encryptedPassword)
	if err != nil {
		return nil, fmt.Errorf("failed to authenticate user: %w", err)
	}

	if user == nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

func (as *authenticationService) validateRegistrationCommand(command *identity.UserRegister) error {
	if err := as.validateUsername(command.Username); err != nil {
		return err
	}

	if err := as.validatePassword(command.Password); err != nil {
		return err
	}

	if err := as.validateEmail(command.Email); err != nil {
		return err
	}

	if command.FirstName == "" || command.LastName == "" {
		return errors.New("first name and last name are required")
	}

	return nil
}

func (as *authenticationService) validateAuthenticationInput(username, password string) error {
	if username == "" {
		return errors.New("username is required")
	}
	if password == "" {
		return errors.New("password is required")
	}
	return nil
}

func (as *authenticationService) validateUsername(username string) error {
	if username == "" {
		return errors.New("username is required")
	}
	if len(username) < 3 || len(username) > 50 {
		return errors.New("username must be between 3 and 50 characters")
	}

	// Username can only contain alphanumeric characters and underscores
	matched, _ := regexp.MatchString("^[a-zA-Z0-9_]+$", username)
	if !matched {
		return common.ErrInvalidUsername
	}

	return nil
}

func (as *authenticationService) validatePassword(password string) error {
	if password == "" {
		return errors.New("password is required")
	}
	if len(password) < 8 {
		return common.ErrWeakPassword
	}

	// Check for at least one uppercase, one lowercase, and one digit
	hasUpper := regexp.MustCompile(`[A-Z]`).MatchString(password)
	hasLower := regexp.MustCompile(`[a-z]`).MatchString(password)
	hasDigit := regexp.MustCompile(`[0-9]`).MatchString(password)

	if !hasUpper || !hasLower || !hasDigit {
		return errors.New("password must contain at least one uppercase letter, one lowercase letter, and one digit")
	}

	return nil
}

func (as *authenticationService) validateEmail(email string) error {
	if email == "" {
		return errors.New("email is required")
	}

	email = strings.TrimSpace(strings.ToLower(email))
	emailRegex := regexp.MustCompile(`^[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,}$`)

	if !emailRegex.MatchString(email) {
		return common.ErrInvalidEmail
	}

	return nil
}

func (as *authenticationService) UserExists(ctx context.Context, username string) (bool, error) {
	userId, err := as.userRepository.GetUserByUsername(ctx, username)
	if err != nil {
		return false, fmt.Errorf("failed to check user existence: %w", err)
	}
	return userId != "", nil
}
