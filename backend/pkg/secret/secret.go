package secret

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"reflect"
	"strings"

	"github.com/caarlos0/env/v11"
)

type Secret string

// Parse loads the environment, with _FILE fallbacks for fields of type Secret.
func Parse[T any](environment map[string]string) (T, error) {
	values := make(map[string]string, len(environment))
	maps.Copy(values, environment)
	prepareFields(reflect.TypeFor[T](), "", values)
	return env.ParseAsWithOptions[T](env.Options{Environment: values})
}

func prepareFields(config reflect.Type, prefix string, values map[string]string) {
	if config.Kind() != reflect.Struct {
		return
	}
	for field := range config.Fields() {
		name, _, _ := strings.Cut(field.Tag.Get("env"), ",")
		if !field.IsExported() || name == "-" {
			continue
		}
		switch {
		case field.Type == reflect.TypeFor[Secret]() && name != "":
			prepareEnv(values, prefix+name)
		case field.Type.Kind() == reflect.Struct:
			prepareFields(field.Type, prefix+field.Tag.Get("envPrefix"), values)
		}
	}
}

func prepareEnv(values map[string]string, name string) {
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
