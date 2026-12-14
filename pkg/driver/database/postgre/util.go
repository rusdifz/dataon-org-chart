package postgre

import "os"

// SSLMode returns the value of envKey, or "disable" if unset.
func SSLMode(envKey string) string {
	if v := os.Getenv(envKey); v != "" {
		return v
	}
	return "disable"
}
