package fixtures

import (
	"net/http"

	"example.com/missing"
)

// The package does not type-check, the rule relies on the partial type information.

func notClosedWithTypeError() int {
	missing.Call()
	resp, err := http.Get("http://example.com/") // MATCH /response body must be closed/
	if err != nil {
		return 0
	}
	return resp.StatusCode
}

func closedWithTypeError() {
	resp, _ := http.Get("http://example.com/")
	defer resp.Body.Close()
}

func passedToUnknownFunction() {
	resp, _ := http.Get("http://example.com/")
	missing.Close(resp.Body)
}

func passedToUnknownType() {
	resp, _ := http.Get("http://example.com/")
	closeUnknown(resp.Body)
}

func closeUnknown(_ missing.Closer) {}
