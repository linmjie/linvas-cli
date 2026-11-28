package account

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

// specialization to get the bytes of the body
// likely to add parameters to specify further http header and body configurations
func (this *Account) GetBody(args ...any) ([]byte, error) {
	response, err := this.Get(args...)
	if err != nil {
		return nil, err
	}

	return io.ReadAll(response.Body)
}

// likely to add parameters to specify further http header and body configurations
func (this *Account) Get(args ...any) (*http.Response, error) {
	url := buildUrl(this.Url, args...)
	// fmt.Println(url)
	request, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Authorization", "Bearer "+this.Token)

	return client.Do(request)
}

func buildUrl(baseUrl string, args ...any) string {
	formatString := strings.Builder{}
	// add the base url to the beginning of the variadic args
	args = append([]any{baseUrl}, args...)
	for range args {
		formatString.WriteString("%v/")
	}
	return fmt.Sprintf(formatString.String(), args...)
}
