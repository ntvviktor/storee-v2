package identity

type EncryptionService interface {
	EncryptPassword(plainPassword string) string
	VerifyPassword(plainPassword string, hashedPassword string) bool
}
