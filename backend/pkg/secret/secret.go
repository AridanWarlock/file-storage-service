package secret

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

type Secret string

// PrepareEnv selects the literal variable first and its _FILE companion as a fallback.
func PrepareEnv(values map[string]string, name string) {
	if value, ok := values[name]; ok {
		values[name] = "value:" + value
		return
	}
	if path := values[name+"_FILE"]; path != "" {
		values[name] = "file:" + path
	}
}

func (s *Secret) UnmarshalText(text []byte) error {
	value := string(text)
	if path, ok := strings.CutPrefix(value, "file:"); ok {
		content, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("read secret file: %w", err)
		}
		value = strings.TrimRight(string(content), "\r\n")
	} else {
		value = strings.TrimPrefix(value, "value:")
	}
	if value == "" {
		return errors.New("secret is empty")
	}
	*s = Secret(value)
	return nil
}
