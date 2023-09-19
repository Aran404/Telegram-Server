package types

import "time"

// These constants are unrelated to other packages.
const (
	Info             = 1
	Error            = 2
	Fatal            = 3
	CheckSlotsDelay  = time.Duration(time.Second * 30)
	JsonMonitorDelay = time.Duration(time.Second * 30)
)
