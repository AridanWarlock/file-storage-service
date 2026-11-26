package core

import "filestorage/pkg/validate"

type PageLimit int32

func (l PageLimit) Validate() error {
	return validate.Check(validate.V.Var(l, "gte=1,lte=1000"))
}
