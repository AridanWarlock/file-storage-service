package upload

import "filestorage/pkg/validate"

type Config struct {
	MaxFiles     int   `env:"UPLOAD_MAX_FILES" envDefault:"20" validate:"gte=1,lte=1000"`
	MaxFileBytes int64 `env:"UPLOAD_MAX_FILE_BYTES" envDefault:"268435456" validate:"gt=0"`                                          // 256 MiB
	MaxBodyBytes int64 `env:"UPLOAD_MAX_BODY_BYTES" envDefault:"1073741824" validate:"gtefield=MaxFileBytes,lt=9223372036854775807"` // 1 GiB
}

func (c Config) Validate() error { return validate.CheckStruct(c) }
