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

func getMapJson(url string) MapJson {
	mapJson := MapJson{}
	req, _ := http.NewRequest("GET", url, nil)

	res, _ := http.DefaultClient.Do(req)

	body, _ := io.ReadAll(res.Body)
	err := json.Unmarshal(body, &mapJson)
	if err != nil {
		fmt.Println("error unmarshalling json:", err)
	}
	return mapJson
}
