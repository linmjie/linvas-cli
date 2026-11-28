package account

import (
	"net/http"
	"strings"
)

type Id = uint64

var client = &http.Client{}

var registry = map[string]Account{}

func Register(name string, token string, url string) Account {
	apiUrl := getApiUrl(url)
	registry[name] = Account{name, token, apiUrl, map[string]Id{}}
	return registry[name]
}

func Get(name string) (Account, bool) {
	account, ok := registry[name]
	return account, ok
}

func getApiUrl(url string) string {
	if strings.HasSuffix(url, "/") {
		url = strings.TrimSuffix(url, "/")
	}
	if !strings.HasSuffix(url, "/api/v1") {
		url += "/api/v1"
	}

	return url
}
