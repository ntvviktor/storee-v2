package service

import (
	log "github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
)

type encryptionService struct{}

func NewEncryptionService() *encryptionService {
	return &encryptionService{}
}

func (es *encryptionService) EncryptPassword(plainPassword string) string {
	hashedByte, err := bcrypt.GenerateFromPassword([]byte(plainPassword), 20)
	if err != nil {
		log.Error("error generating hashed password from plain text")
		return ""
	}
	return string(hashedByte)
}

func (es *encryptionService) VerifyPassword(plainPassword string, hashedPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(plainPassword))
	if err != nil {
		log.Error("error when comparing password")
		return false
	}

	return true
}
