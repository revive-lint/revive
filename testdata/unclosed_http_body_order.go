package fixtures

import "net/http"

func severalNotClosed() {
	a, _ := http.Get("http://example.com/")
	b, _ := http.Get("http://example.com/")
	c, _ := http.Get("http://example.com/")
	d, _ := http.Get("http://example.com/")
	e, _ := http.Get("http://example.com/")
	f, _ := http.Get("http://example.com/")
	http.Get("http://example.com/")
	_, _, _, _, _, _ = a.Status, b.Status, c.Status, d.Status, e.Status, f.Status
}
