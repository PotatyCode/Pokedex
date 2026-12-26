package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func getLocationJsonBytes(url string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("error with http request %v", url)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error with setting http client")
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}
	return body, nil
}
func getLocationJsonStruct(locationJsonBytes []byte) (Location, error) {
	locationJsonStruct := Location{}
	err := json.Unmarshal(locationJsonBytes, &locationJsonStruct)
	if err != nil {
		return locationJsonStruct, err
	}
	return locationJsonStruct, nil
}
