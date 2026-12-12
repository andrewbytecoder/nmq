package jwt

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// NewNumericDate constructs a new *NumericDate from a standard library time.Time struct.
// It will truncate the timestamp according to the precision specified in jwt.TimePrecision.
func NewNumericDate(t time.Time) *jwt.NumericDate {
	return jwt.NewNumericDate(t)
}
