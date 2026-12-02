package credentials

import (
	accountsports "github.com/refactorroom/go-fiber-e-commerce/internal/application/ports/accounts"
	"sync"

	"github.com/refactorroom/go-fiber-e-commerce/pkg/argon2id"
)

type Argon2 struct{}

var dummyHash = sync.OnceValues(func() (string, error) {
	return argon2id.CreateHash("dummy login hash, never used for a real account", argon2id.DefaultParams)
})

func (Argon2) Hash(password string) (string, error) {
	return argon2id.CreateHash(password, argon2id.DefaultParams)
}

func (Argon2) Verify(password, hash string) (bool, error) {
	if hash == "" {
		dummy, err := dummyHash()
		if err != nil {
			return false, err
		}
		_, err = argon2id.ComparePasswordAndHash(password, dummy)
		return false, err
	}
	return argon2id.ComparePasswordAndHash(password, hash)
}

var _ accountsports.Passwords = Argon2{}
