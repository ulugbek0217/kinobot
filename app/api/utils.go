package api

import "fmt"

func colorStatus(status int) string {
	switch {
	case status >= 200 && status < 300:
		return fmt.Sprintf("\x1b[42m %d \x1b[0m", status) // Yashil
	case status >= 300 && status < 400:
		return fmt.Sprintf("\x1b[43m %d \x1b[0m", status) // Sariq
	case status >= 400 && status < 500:
		return fmt.Sprintf("\x1b[41m %d \x1b[0m", status) // Qizil
	default:
		return fmt.Sprintf("\x1b[41m %d \x1b[0m", status) // To'q qizil
	}
}

func colorMethod(method string) string {
	switch method {
	case "GET":
		return "\x1b[44m GET \x1b[0m" // Ko'k
	case "POST":
		return "\x1b[42m POST \x1b[0m" // Yashil
	case "PUT":
		return "\x1b[43m PUT \x1b[0m" // Sariq
	case "DELETE":
		return "\x1b[41m DELETE \x1b[0m" // Qizil
	default:
		return method
	}
}
