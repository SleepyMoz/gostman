package report

import "os"

const noColorVariable = "NO_COLOR"

const forceColorVariable = "FORCE_COLOR"

func SupportsColor(file *os.File) bool {
	if os.Getenv(noColorVariable) != "" {
		return false
	}
	switch os.Getenv(forceColorVariable) {
	case "", "0", "false":
		return acceptsEscapes(file)
	default:
		return true
	}
}
