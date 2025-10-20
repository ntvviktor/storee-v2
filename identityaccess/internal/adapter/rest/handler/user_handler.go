package handler

import (
	"storee.com/e-commerce/internal/application"
	"storee.com/e-commerce/internal/domain/model/identity"
)

type UserHandler struct {
	config  string
	service application.AuthenticationService
}

func NewUserHandler(
	config string,
	service application.AuthenticationService,
	userRepo identity.UserRepository,
) *UserHandler {
	return &UserHandler{
		config:  config,
		service: service,
	}
}
