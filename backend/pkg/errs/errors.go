package errs

import "errors"

var (
	InvalidInput  = errors.New("invalid input")
	TooLarge      = errors.New("size limit exceeded")
	NotFound      = errors.New("not found")
	CommitUnknown = errors.New("transaction commit outcome is unknown")
	CleanupFailed = errors.New("cleanup failed")
)
