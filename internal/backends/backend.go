package backends

import (
	"net/http/httputil"
	"net/url"
)

type Backend struct {
	Name       string
	URL        *url.URL
	HealthPath string
	Proxy      *httputil.ReverseProxy
}
