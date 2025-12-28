package abs

type TokenService interface {
	GenerateToken(userID string, secret []byte) (string, error)
	VerifyToken(token string,secret []byte) (string, error)
}
