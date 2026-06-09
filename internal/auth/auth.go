package auth

import (
	"net/http"
	"strings"

	"github.com/AlexandrKudryavtsev/go-api-gateway/config"
)

type Auth struct {
	enabled bool
	header  string
	keys    map[string]struct{}
}

func New(cfg config.AuthConfig) *Auth {
	keys := make(map[string]struct{}, len(cfg.Keys))

	for _, key := range cfg.Keys {
		keys[strings.TrimSpace(key)] = struct{}{}
	}

	return &Auth{
		enabled: cfg.Enabled,
		header:  strings.TrimSpace(cfg.Header),
		keys:    keys,
	}
}

func (a *Auth) APIKey(r *http.Request) string {
	return r.Header.Get(a.header)
}

func (a *Auth) Authorize(r *http.Request) bool {
	if !a.enabled {
		return true
	}

	key := a.APIKey(r)
	if key == "" {
		return false
	}

	_, ok := a.keys[strings.TrimSpace(key)]

	return ok
}
