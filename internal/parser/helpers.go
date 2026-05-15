package parser

import (
	"fmt"
	"strconv"
	"strings"
)

func requiredString(row map[string]string, field string) (string, error) {
	value, ok := row[field]
	if !ok {
		return "", invalidFormat("field %s is missing", field)
	}
	value = strings.TrimSpace(value)
	if value == "" {
		return "", invalidFormat("field %s is empty", field)
	}

	return value, nil
}

func requiredInt(row map[string]string, field string) (int, error) {
	value, err := requiredString(row, field)
	if err != nil {
		return 0, err
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, invalidFormat("field %s must be integer, got %q", field, value)
	}

	return parsed, nil
}

func optionalInt(row map[string]string, field string) (int, error) {
	rawValue, ok := row[field]
	if !ok {
		return 0, invalidFormat("field %s is missing", field)
	}

	value := strings.TrimSpace(rawValue)
	if value == "" || strings.EqualFold(value, "N/A") {
		return 0, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, invalidFormat("field %s must be integer or N/A, got %q", field, value)
	}

	return parsed, nil
}

func rowError(section string, index int, err error) error {
	return fmt.Errorf("parse row %d in section %s: %w", index+1, section, err)
}

func cloneMap(source map[string]string) map[string]string {
	cloned := make(map[string]string, len(source))
	for key, value := range source {
		cloned[key] = value
	}

	return cloned
}
