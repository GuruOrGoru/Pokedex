package utility

import "strings"

func CleanInput(in string) []string {
	lowerIn := strings.ToLower(in)
	splittedIn := strings.Fields(lowerIn)
	return splittedIn
}
