package testutils

import (
	"encoding/json"
	"fmt"
	"strings"
)

// JSONAssertArgs specifies an assertion to perform on a JSON object.
// Use the provided constructors to create valid assertion arguments.
type JSONAssertArgs struct {
	key                string
	predicate          func(any) bool
	failureMessageFunc func(any) string
}

func AssertJSON(
	t TestingT,
	input string,
	args ...JSONAssertArgs,
) {
	t.Helper()

	var jsonObject map[string]any

	if err := json.Unmarshal([]byte(input), &jsonObject); err != nil {
		t.Fatalf("could not convert %s to JSON: %v", input, err)
	}

	for _, arg := range args {
		value, ok := jsonObject[arg.key]

		if !ok {
			t.Errorf("missing JSON key: %s", arg.key)
			continue
		}

		if !arg.predicate(value) {
			t.Error(arg.failureMessageFunc(value))
		}
	}
}

func NewJSONEqualArgs[T comparable](key string, expected T) JSONAssertArgs {
	return JSONAssertArgs{
		key: key,
		predicate: func(value any) bool {
			got, ok := value.(T)
			return ok && got == expected
		},
		failureMessageFunc: func(value any) string {
			return fmt.Sprintf("got JSON[%s]=%v, want %v", key, value, expected)
		},
	}
}

func NewJSONStringContainsArgs(key, expected string) JSONAssertArgs {
	return JSONAssertArgs{
		key: key,
		predicate: func(value any) bool {
			str, ok := value.(string)
			return ok && strings.Contains(str, expected)
		},
		failureMessageFunc: func(value any) string {
			return fmt.Sprintf("got JSON[%s]=%v, want a string containing %q", key, value, expected)
		},
	}
}
