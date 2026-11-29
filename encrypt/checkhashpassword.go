package encrypt

import (
	"runtime/debug"

	"github.com/Lcat-Technologies/eardrum-interfaces/errors"
	"github.com/Lcat-Technologies/eardrum-prefix/logs"
	"golang.org/x/crypto/bcrypt"
)

// CheckPassword compares a provided password with the hashed version to find out if they match. It returns nil on success or error if they don't match
func CheckPassword(hashedpassword string, password string) error {
	err := bcrypt.CompareHashAndPassword([]byte(hashedpassword), []byte(password))
	if err != nil {
		err1 := errors.New(errors.EARAuthPasswordMismatch, err)
		entry := err1.Log("", "", string(debug.Stack()))
		logs.Global.Add(entry)
		return err1
	}
	return nil
}
