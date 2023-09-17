package types

import "errors"

var (
	NoUser       error = errors.New("No Payment ID found in database.")
	Unauthorized error = errors.New("User is not authorized.")
)
