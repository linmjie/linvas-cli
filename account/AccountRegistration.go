package account

import (
	"net/http"
	"strings"
)

type Id = uint64

var client = &http.Client{}

// maybe I'll put the cli stuff in this package so this doesn't have to be public
var Registry = map[string]Account{}

func Register(name string, token string, url string) Account {
	apiUrl := getApiUrl(url)
	Registry[name] = Account{name, token, apiUrl, map[string]Id{}}
	return Registry[name]
}

func Get(name string) (Account, bool) {
	account, ok := Registry[name]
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
