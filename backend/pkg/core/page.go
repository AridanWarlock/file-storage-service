package core

import "file-storage-service/pkg/validate"

type PageLimit int32

func (limit PageLimit) Validate() error {
	return validate.V(limit >= 1 && limit <= 1000, "limit must be between 1 and 1000")
}
