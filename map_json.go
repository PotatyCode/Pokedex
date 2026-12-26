package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type MapJson struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func getMapJsonStruct(mapJsonBytes []byte) MapJson {
	mapJson := MapJson{}
	err := json.Unmarshal(mapJsonBytes, &mapJson)
	if err != nil {
		fmt.Println("error unmarshalling json:", err)
	}
	return mapJson
}
func getMapJsonBytes(url string) ([]byte, error) {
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
