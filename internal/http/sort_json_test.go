package transport_http

import (
	"strings"
	"testing"
	"unicode"
)

func TestFieldOrderIsSorted(t *testing.T) {
	for _, example := range examples {
		sortedBytes, err := jsonWithSortedFields([]byte(example[0]))
		if err != nil {
			t.Errorf("failed to sort json - %s", err.Error())
			return
		}
		actual := removeAllWhitespace(string(sortedBytes))
		expected := removeAllWhitespace(example[1])
		if expected != actual {
			t.Errorf("json mismatch. Expected %s, got %s", expected, actual)
			return
		}
	}
}

var (
	examples = [][]string{
		{json_1_orig, json_1_sorted},
		{json_2_orig, json_2_sorted},
	}
)

const (
	json_1_orig = `
{
    "something": ["a", 1, 2],
    "b": "abcde",
    "a": 1
}`

	json_1_sorted = `
{
    "a": 1,
    "b": "abcde",
    "something": ["a", 1, 2]
}`

	json_2_orig = `
	{
        "something": ["a", 1, 2],
        "a": 1,
		"b": {
		    "e2": "abcde",
			"e1": "abcde",
			"f1": "abcde"
        }
	}`
	json_2_sorted = `
	{
	    "a": 1,
        "b": {
			"e1": "abcde",
		    "e2": "abcde",
			"f1": "abcde"
        },
        "something": ["a", 1, 2]
	}`
)

func removeAllWhitespace(str string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return r
	}, str)
}
