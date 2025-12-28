package shared

import "fmt"

func GetMessage(serviceName string) string {
	return fmt.Sprintf("Hello from %s (using shared library)", serviceName)
}
