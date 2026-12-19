package database

import "errors"

// ErrCGORequired is returned when the sqlite driver is selected but the binary was built without CGO.
var ErrCGORequired = errors.New("CGO is required for the sqlite driver")
