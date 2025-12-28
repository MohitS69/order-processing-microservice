package abs

type Hasher interface {
	GenerateHash(password string) (string, error)
	CompareHash(password string, hash string) (bool, error)
}
