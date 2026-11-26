package errs

import "errors"

var (
	InvalidInput         = errors.New("invalid input")
	TooLarge             = errors.New("size limit exceeded")
	UnsupportedMediaType = errors.New("unsupported media type")
	NotFound             = errors.New("not found")
	Conflict             = errors.New("conflict")
	Unavailable          = errors.New("service unavailable")
	CommitUnknown        = errors.New("transaction commit outcome is unknown")
)
