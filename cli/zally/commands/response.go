package commands

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
)

// readJSONResponse validates and decodes the response while retaining its original bytes.
func readJSONResponse(response *http.Response, result interface{}) ([]byte, error) {
	defer response.Body.Close()
	body, err := ioutil.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"Cannot submit file for linting. HTTP Status: %d, Response: %s", response.StatusCode, string(body))
	}
	if err := json.Unmarshal(body, result); err != nil {
		return nil, err
	}
	return body, nil
}
