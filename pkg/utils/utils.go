package utils

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/metalsoft-io/metalcloud-cli/pkg/formatter"
	"github.com/spf13/viper"
	"gopkg.in/yaml.v3"
)

func CreateSlug(input string) string {
	reg, err := regexp.Compile("[^a-zA-Z0-9]+")
	if err != nil {
		panic(err)
	}

	processedString := reg.ReplaceAllString(input, " ")

	processedString = strings.TrimSpace(processedString)

	slug := strings.ReplaceAll(processedString, " ", "-")

	slug = strings.ToLower(slug)

	return slug
}

func GetFloat32FromString(input string) (float32, error) {
	result, err := strconv.ParseFloat(input, 32)
	if err != nil {
		return 0, err
	}

	return float32(result), nil
}

// GetInt64SliceFromStrings parses each element of inputs as an int64,
// failing on the first value that is not a valid integer.
func GetInt64SliceFromStrings(inputs []string) ([]int64, error) {
	result := make([]int64, 0, len(inputs))
	for _, input := range inputs {
		value, err := GetInt64FromString(input)
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	return result, nil
}

func GetInt64FromString(input string) (int64, error) {
	result, err := strconv.ParseInt(input, 10, 64)
	if err != nil {
		return 0, err
	}

	return result, nil
}

// ErrTooLarge is returned by CopyLimited when the source holds more than the limit.
var ErrTooLarge = errors.New("data exceeds the size limit")

// CopyLimited copies src to dst like io.Copy, but stops and returns ErrTooLarge once more than
// limit bytes have come through. Use it for decompressed or downloaded data, whose size is not known
// in advance, so a small archive cannot fill the disk.
func CopyLimited(dst io.Writer, src io.Reader, limit int64) (int64, error) {
	n, err := io.Copy(dst, io.LimitReader(src, limit+1))
	if err != nil {
		return n, err
	}
	if n > limit {
		return n, fmt.Errorf("%w of %d bytes", ErrTooLarge, limit)
	}
	return n, nil
}

// IntToInt32 converts value to int32, failing instead of wrapping when it is out of range.
// name is the value's name in the error, such as "mtu".
func IntToInt32[T ~int | ~int64](value T, name string) (int32, error) {
	if int64(value) < math.MinInt32 || int64(value) > math.MaxInt32 {
		return 0, fmt.Errorf("%s %d is out of range (%d to %d)", name, int64(value), math.MinInt32, math.MaxInt32)
	}
	return int32(value), nil
}

// GetInt32FromString parses input as an int32, failing instead of wrapping when it is out of range.
func GetInt32FromString(input string, name string) (int32, error) {
	value, err := GetInt64FromString(input)
	if err != nil {
		return 0, err
	}
	return IntToInt32(value, name)
}

func ReadConfigFromPipe() ([]byte, error) {
	stat, _ := os.Stdin.Stat()
	if (stat.Mode() & os.ModeCharDevice) != 0 {
		return nil, fmt.Errorf("no data piped to stdin")
	}

	var content = make([]byte, 100000)
	size, err := os.Stdin.Read(content)
	if err != nil {
		return nil, err
	}

	return content[:size], nil
}

func ReadConfigFromFile(configSource string) ([]byte, error) {
	content, err := os.ReadFile(configSource) // #nosec G304 -- path comes from the CLI user's flags or config
	if err != nil {
		return nil, err
	}

	return content, nil
}

func ReadConfigFromPipeOrFile(configSource string) ([]byte, error) {
	if configSource == "" {
		return nil, nil
	}

	if configSource == "pipe" {
		return ReadConfigFromPipe()
	}

	return ReadConfigFromFile(configSource)
}

func UnmarshalContent(content []byte, destination any) error {
	if len(content) == 0 {
		return fmt.Errorf("no content to unmarshal")
	}

	format := strings.ToLower(viper.GetString(formatter.ConfigFormat))

	switch format {
	case "json":
		err := json.Unmarshal(content, destination)
		if err != nil {
			return fmt.Errorf("failed to unmarshal content: %w", err)
		}
	case "yaml":
		err := unmarshalYAML(content, destination)
		if err != nil {
			return fmt.Errorf("failed to unmarshal content: %w", err)
		}
	default:
		err := json.Unmarshal(content, destination)
		if err != nil {
			err = unmarshalYAML(content, destination)
			if err != nil {
				return fmt.Errorf("failed to unmarshal content: %w", err)
			}
		}
	}

	return nil
}

// unmarshalYAML decodes YAML by first converting it to JSON, then unmarshaling
// that JSON into the destination. Destinations are typically SDK types that
// carry only `json` tags (camelCase) plus custom UnmarshalJSON methods for
// oneOf discrimination and required-property validation. yaml.Unmarshal ignores
// both: it matches against lowercased Go field names, so camelCase keys (e.g.
// vrfAllocationStrategies, resourceId) bind to nothing and are silently
// dropped, and oneOf wrappers never populate. Routing through JSON makes YAML
// input behave identically to JSON input.
func unmarshalYAML(content []byte, destination any) error {
	var intermediate interface{}
	if err := yaml.Unmarshal(content, &intermediate); err != nil {
		return err
	}

	jsonBytes, err := json.Marshal(intermediate)
	if err != nil {
		return err
	}

	return json.Unmarshal(jsonBytes, destination)
}

func ProcessFilterStringSlice(filter []string) []string {
	parts := make([]string, len(filter))

	if len(filter) == 1 {
		parts[0] = strings.TrimSpace(filter[0])
		return parts
	}

	for i, part := range filter {
		part = strings.TrimSpace(part)

		prefix := ""
		if i > 0 {
			prefix = "$or:"
		}

		if strings.HasPrefix(part, "-") {
			parts[i] = prefix + "$not:$eq:" + strings.TrimPrefix(part, "-")
		} else {
			parts[i] = prefix + "$eq:" + part
		}
	}

	return parts
}
