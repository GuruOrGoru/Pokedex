package utility

import "testing"

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    "  hello  world  ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "foo bar baz",
			expected: []string{"foo", "bar", "baz"},
		},
	}

	for _, c := range cases {
		results := CleanInput(c.input)

		if len(results) != len(c.expected) {
			t.Errorf("Error %v is not as same as %v", results, c.expected)
		}

		for i := range results {
			if results[i] != c.expected[i] {
				t.Errorf("Error %v is not as same as %v", results[i], c.expected[i])
			}
		}
	}
}
