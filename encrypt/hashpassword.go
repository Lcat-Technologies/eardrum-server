package encrypt

import (
	"runtime/debug"

	"github.com/Lcat-Technologies/eardrum-interfaces/errors"
	"github.com/Lcat-Technologies/eardrum-prefix/logs"
	"github.com/rs/zerolog/log"
	"golang.org/x/crypto/bcrypt"
)

// encrypts plain text passwords
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	if err != nil {
		log.Error().Str("password", password).Msg(err.Error())
		err1 := errors.New(errors.EARAuthPasswordHashingFailed, err)
		entry := err1.Log("", "", string(debug.Stack()))
		logs.Global.Add(entry)
		return "", err1
	}
	return string(bytes), nil
}
