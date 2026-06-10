package security

import "strings"

var commonSecretKeys = []string{
	"api_key",
	"apikey",
	"authorization",
	"token",
	"password",
}

func Redact(input string) string {
	output := input
	for _, key := range commonSecretKeys {
		output = strings.ReplaceAll(output, key, "[redacted-key]")
	}
	return output
}
