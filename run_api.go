package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/TrueBlocks/trueblocks-chifra/v6/pkg/file"
)

func (t *TestCase) ApiTest() (string, error) {
	url := "http://" + apiSvc.ApiUrl() + "/" + t.Route + "?" + t.ApiOptions
	request, err := http.NewRequest("GET", url, nil) // Default to GET request
	if err != nil {
		fmt.Println("Error creating request:", err)
		return "", err
	}

	// Set the User-Agent header
	request.Header.Set("User-Agent", "testRunner")
	if t.TestCache != "" {
		request.Header.Set("X-TB-Test-Cache", t.TestCache)
	}

	// A test's _curl.txt file, kept beside its gold files, gives the request's method
	// (-X), headers (-H) and form body (-d), as the curl command line would.
	if curlFn := t.CurlFile(); curlFn != "" {
		for _, line := range file.AsciiFileToLines(curlFn) {
			flag, value, _ := strings.Cut(strings.TrimSpace(line), " ")
			value = strings.Trim(strings.TrimSpace(value), "\"")
			switch flag {
			case "-X":
				request.Method = value
			case "-H":
				if key, val, found := strings.Cut(value, ": "); found {
					request.Header.Set(key, val)
				}
			case "-d":
				request.Body = io.NopCloser(strings.NewReader(value))
				request.ContentLength = int64(len(value))
			}
		}
	}

	// Create an HTTP client and send the request
	client := &http.Client{}
	response, err := client.Do(request)
	if err != nil {
		fmt.Println("Error making request:", err)
		return "", err
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		fmt.Println("Error reading response body:", err)
		return "", err
	}

	return string(body), nil
}
