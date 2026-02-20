package repositories

import "time"

type TokenParam struct {
	TokenName      string
	TokenPath      string
	TokenExpiresIn time.Time
}
