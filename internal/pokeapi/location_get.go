package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) GetLocation(areaName string) (RespLocationArea, error) {
	url := baseURL + "/location-area/" + areaName

	if output, ok := c.cache.Get(url); ok {
		params := RespLocationArea{}
		err := json.Unmarshal(output, &params)
		if err != nil {
			return RespLocationArea{}, err
		}
		return params, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return RespLocationArea{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return RespLocationArea{}, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll((resp.Body))
	if err != nil {
		return RespLocationArea{}, err
	}

	params := RespLocationArea{}
	err = json.Unmarshal(body, &params)
	if err != nil {
		return RespLocationArea{}, err
	}

	c.cache.Add(url, body)
	return params, nil
}
