package validation

import (
	"fmt"
	"net/mail"
	"reflect"
	"strconv"
	"strings"
	"unicode/utf8"
)

type Errors map[string]string

func (e Errors) Error() string {
	return "validation failed"
}

func Validate(s any) error {
	errs := Errors{}
	v := reflect.ValueOf(s)
	t := v.Type()

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		rules := field.Tag.Get("validate")
		if rules == "" {
			continue
		}

		name := field.Tag.Get("json")
		if name == "" {
			name = field.Name
		}

		value := v.Field(i)
		if msg := checkField(value, rules); msg != "" {
			errs[name] = msg
		}
	}

	if len(errs) > 0 {
		return errs
	}
	return nil
}

func checkField(value reflect.Value, rules string) string {
	str := value.String()

	for rule := range strings.SplitSeq(rules, ",") {
		key, param, _ := strings.Cut(rule, "=")

		switch key {
		case "required":
			if strings.TrimSpace(str) == "" {
				return "is required"
			}
		case "min":
			n, _ := strconv.Atoi(param)
			if utf8.RuneCountInString(str) < n {
				return fmt.Sprintf("must be at least %d characters", n)
			}
		case "max":
			n, _ := strconv.Atoi(param)
			if utf8.RuneCountInString(str) > n {
				return fmt.Sprintf("must be at most %d characters", n)
			}
		case "email":
			if _, err := mail.ParseAddress(str); err != nil {
				return "must be a valid email"
			}
		}
	}
	return ""
}
