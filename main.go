package main

import (
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
)

type Validator struct{}

func (v *Validator) Min(field reflect.Value, fieldType reflect.StructField, minStr string) error {
	if fieldType.Type.Kind() == reflect.Int {
		intValue := field.Int()
		minValue, errMinInt := strconv.Atoi(minStr)
		if errMinInt != nil {
			return fmt.Errorf("invalid min length: %s", minStr)
		}
		if intValue < int64(minValue) {
			return fmt.Errorf("%s must be greater than %s", fieldType.Name, minStr)
		}
	} else if fieldType.Type.Kind() == reflect.String {
		strValue := field.String()
		minLen, errMinString := strconv.Atoi(minStr)
		if errMinString != nil {
			return fmt.Errorf("invalid min length: %s", minStr)
		}

		runeCount := len([]rune(strValue))

		if runeCount < minLen {
			return fmt.Errorf("%s length must be >= %d characters", fieldType.Name, minLen)
		}
	}
	return nil
}

func (v *Validator) Max(field reflect.Value, fieldType reflect.StructField, maxStr string) error {
	if fieldType.Type.Kind() == reflect.Int {
		intValue := field.Int()
		maxValue, errMaxInt := strconv.Atoi(maxStr)
		if errMaxInt != nil {
			return fmt.Errorf("invalid max length: %s", maxStr)
		}
		if intValue > int64(maxValue) {
			return fmt.Errorf("%s must be less than %s", fieldType.Name, maxStr)
		}
	} else if fieldType.Type.Kind() == reflect.String {
		strValue := field.String()
		maxLen, errMaxString := strconv.Atoi(maxStr)
		if errMaxString != nil {
			return fmt.Errorf("invalid max length: %s", maxStr)
		}

		runeCount := len([]rune(strValue))

		if runeCount > maxLen {
			return fmt.Errorf("%s length must be <= %d characters", fieldType.Name, maxLen)
		}
	}
	return nil
}

func (v *Validator) RegexValidate(val string, regex string) error {
	matched, err := regexp.MatchString(regex, val)
	if err != nil {
		return err
	}
	if !matched {
		return fmt.Errorf("Ivalid email address: %s", val)
	}
	return nil
}

func Validate(s any) error {
	v := reflect.ValueOf(s)
	t := reflect.TypeOf(s)

	for i := 0; i < t.NumField(); i++ {
		fieldType := t.Field(i)
		fieldValue := v.Field(i)

		validate := fieldType.Tag.Get("validate")
		parts := strings.Split(validate, ";")

		for _, part := range parts {
			validator := &Validator{}
			validateValue := strings.Split(part, "=")
			switch validateValue[0] {
			case "min":
				if err := validator.Min(fieldValue, fieldType, validateValue[1]); err != nil {
					return err
				}
			case "max":
				if err := validator.Max(fieldValue, fieldType, validateValue[1]); err != nil {
					return err
				}
			case "regexp":
				if err := validator.RegexValidate(fieldValue.String(), validateValue[1]); err != nil {
					return err
				}
			}
		}
	}

	return nil
}

type User struct {
	Name  string `validate:"min=3"`
	Age   int    `validate:"min=18;max=65"`
	Email string `validate:"regexp=^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\\.[a-zA-Z]{2,}$"`
}

func main() {
	User := User{
		Name:  "John Doe",
		Age:   25,
		Email: "test@test.test",
	}
	err := Validate(User)
	if err != nil {
		fmt.Println(err)
	}
}
