package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
	"storee.com/e-commerce/internal/adapter/rest/dto"
	"storee.com/e-commerce/internal/domain/model/common"
	"storee.com/e-commerce/internal/domain/model/identity"
)

func (uh *UserHandler) RegisterUser(ctx *gin.Context) {
	var req dto.RegisterUserRequest

	if err := ctx.ShouldBindJSON(&req); err != nil {
		log.Errorf("failed to bind request: %v", err)
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "INVALID_REQUEST",
			Message: "Invalid request body: " + err.Error(),
		})
		return
	}

	command := identity.UserRegister{
		Username:    req.Username,
		Password:    req.Password,
		FirstName:   req.FirstName,
		LastName:    req.LastName,
		Email:       req.Email,
		PhoneNumber: req.PhoneNumber,
	}

	userId, err := uh.service.RegisterUser(ctx.Request.Context(), &command)
	if err != nil {
		uh.handleRegistrationError(ctx, err)
		return
	}

	ctx.JSON(http.StatusCreated, dto.RegisterUserResponse{
		UserId:  userId,
		Message: "User registered successfully",
	})
}

func (uh *UserHandler) handleRegistrationError(ctx *gin.Context, err error) {
	log.Errorf("registration error: %v", err)

	switch {
	case errors.Is(err, common.ErrUserAlreadyExists):
		ctx.JSON(http.StatusConflict, dto.ErrorResponse{
			Error:   "USER_ALREADY_EXISTS",
			Message: "A user with this username or email already exists",
		})
	case errors.Is(err, common.ErrInvalidEmail):
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "INVALID_EMAIL",
			Message: "The email format is invalid",
		})
	case errors.Is(err, common.ErrWeakPassword):
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "WEAK_PASSWORD",
			Message: "Password does not meet security requirements",
		})
	case errors.Is(err, common.ErrInvalidUsername):
		ctx.JSON(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "INVALID_USERNAME",
			Message: "Username format is invalid",
		})
	default:
		ctx.JSON(http.StatusInternalServerError, dto.ErrorResponse{
			Error:   "INTERNAL_ERROR",
			Message: "An error occurred while registering the user",
		})
	}
}
