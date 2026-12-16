package abs

type TokenService interface {
	GenerateToken(userID string, tokenType string) (string, error)
	VerifyToken(token string, tokenType string) (string, error)
}
