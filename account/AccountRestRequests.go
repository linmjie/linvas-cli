package account

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type fileRequestResponse struct {
	Url          string  `json:"upload_url"`
	UploadParams *string `json:"upload_params,omitempty"` // placeholder type
}

func (this *Account) UploadFile(filePath string, args ...any) (*http.Response, error) {
	stat, err := os.Stat(filePath)
	if err != nil {
		return nil, err
	}

	url := buildUrl(this.Url, args...)
	request, err := http.NewRequest(http.MethodPost, url, nil)
	if err != nil {
		return nil, err
	}

	request.Form.Set("name", stat.Name())
	request.Form.Set("size", string(stat.Size()))

	request.Header.Set("Authorization", "Bearer "+this.Token)

	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}

	buf, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}

	var requestResponse fileRequestResponse
	if err := json.Unmarshal(buf, &requestResponse); err != nil {
		return nil, err
	}

	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var requestBody bytes.Buffer
	writer := multipart.NewWriter(&requestBody)
	part, err := writer.CreateFormFile("file", filepath.Base(filePath))
	if err != nil {
		return nil, fmt.Errorf("failed to create form file: %w", err)
	}

	if _, err := io.Copy(part, file); err != nil {
		return nil, fmt.Errorf("failed to copy file content: %w", err)
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("failed to close writer: %w", err)
	}

	request, err = http.NewRequest(http.MethodPost, requestResponse.Url, &requestBody)
	if err != nil {
		return nil, err
	}

	return nil, nil
}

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
