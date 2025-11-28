// internal/validation/validate.go
package validation

import (
	"errors"
	"regexp"
	"strings"
)

var emailRx = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

func NotEmptyBody(b []byte) error {
	if len(strings.TrimSpace(string(b))) == 0 {
		return errors.New("body tidak boleh kosong")
	}
	return nil
}

func ValidateEmail(email string) error {
	if !emailRx.MatchString(email) {
		return errors.New("format email tidak valid")
	}
	return nil
}

func ValidateStringLen(s string, min, max int) error {
	if len(s) < min {
		return errors.New("panjang minimal tidak terpenuhi")
	}
	if len(s) > max {
		return errors.New("panjang maksimal terlewati")
	}
	return nil
}

func ValidatePrice(p float64) error {
	if p <= 0 {
		return errors.New("price harus > 0")
	}
	return nil
}