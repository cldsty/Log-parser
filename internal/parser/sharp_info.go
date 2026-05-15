package parser

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/cldsty/log-parser/internal/domain"
)

// ParseSharpInfoFile opens and parses an ibdiagnet2.sharp_an_info file.
func ParseSharpInfoFile(path string) ([]domain.SharpInfo, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open sharp_an_info file: %w", err)
	}
	defer file.Close()

	return ParseSharpInfo(file)
}

// ParseSharpInfo parses SW_GUID key-value blocks from sharp_an_info.
func ParseSharpInfo(r io.Reader) ([]domain.SharpInfo, error) {
	scanner := bufio.NewScanner(r)

	var result []domain.SharpInfo
	var current map[string]string
	lineNumber := 0

	flush := func() error {
		if current == nil {
			return nil
		}

		info, err := buildSharpInfo(current)
		if err != nil {
			return err
		}

		result = append(result, info)
		current = nil
		return nil
	}

	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || isSeparator(line) {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return nil, invalidFormat("invalid sharp_an_info line %d: expected key=value", lineNumber)
		}

		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if key == "" {
			return nil, invalidFormat("invalid sharp_an_info line %d: empty key", lineNumber)
		}

		if key == "SW_GUID" {
			if err := flush(); err != nil {
				return nil, err
			}
			current = map[string]string{key: value}
			continue
		}

		if current == nil {
			return nil, invalidFormat("invalid sharp_an_info line %d: parameter before SW_GUID", lineNumber)
		}
		current[key] = value
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read sharp_an_info: %w", err)
	}
	if err := flush(); err != nil {
		return nil, err
	}

	if len(result) == 0 {
		return nil, invalidFormat("sharp_an_info contains no SW_GUID blocks")
	}

	return result, nil
}

func buildSharpInfo(values map[string]string) (domain.SharpInfo, error) {
	switchGUID := strings.TrimSpace(values["SW_GUID"])
	if switchGUID == "" {
		return domain.SharpInfo{}, invalidFormat("sharp_an_info block has empty SW_GUID")
	}

	endianness, err := requiredInt(values, "endianness")
	if err != nil {
		return domain.SharpInfo{}, fmt.Errorf("parse sharp_an_info block %s: %w", switchGUID, err)
	}
	enableEndiannessPerJob, err := requiredInt(values, "enable_endianness_per_job")
	if err != nil {
		return domain.SharpInfo{}, fmt.Errorf("parse sharp_an_info block %s: %w", switchGUID, err)
	}
	reproducibilityDisable, err := requiredInt(values, "reproducibility_disable")
	if err != nil {
		return domain.SharpInfo{}, fmt.Errorf("parse sharp_an_info block %s: %w", switchGUID, err)
	}

	return domain.SharpInfo{
		SwitchGUID:             switchGUID,
		Endianness:             endianness,
		EnableEndiannessPerJob: enableEndiannessPerJob,
		ReproducibilityDisable: reproducibilityDisable,
		RawAttributes:          cloneMap(values),
	}, nil
}

func isSeparator(line string) bool {
	return strings.Trim(line, "-") == ""
}
