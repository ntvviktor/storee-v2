package handler

import "storee.com/e-commerce/internal/domain/model/identity"

type UserHandler struct {
	config   string
	service  identity.AuthenticationService
	userRepo identity.UserRepository
}

func NewUserHandler(
	config string,
	service identity.AuthenticationService,
	userRepo identity.UserRepository,
) *UserHandler {
	return &UserHandler{
		config:   config,
		service:  service,
		userRepo: userRepo,
	}
}
