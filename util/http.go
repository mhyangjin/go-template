package util

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go-template/logger"
	"io"
	"net/http"
	"time"
)

type CommonResponse struct {
	CreatedAt string `json:"created_at,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
	Data      any    `json:"data,omitempty"`
}

type ErrorResponse struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

var defaultClient = &http.Client{
	Transport: &http.Transport{
		MaxIdleConns:        1000,
		MaxIdleConnsPerHost: 500,
		IdleConnTimeout:     90 * time.Second,
	},
}

// PostJSON sends a POST request with a JSON body and custom headers.
func PostJSON(url string, body interface{}, headers map[string]string) (*CommonResponse, *ErrorResponse) {
	jsonData, err := json.Marshal(body)
	if err != nil {
		logger.Error("error marshaling JSON: ", err)
		var errResp ErrorResponse
		errResp.Error.Code = "JSON_MARSHAL_ERROR"
		errResp.Error.Message = err.Error()
		return nil, &errResp
	}

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		logger.Error("error creating request: ", err)
		var errResp ErrorResponse
		errResp.Error.Code = "JSON_MARSHAL_ERROR"
		errResp.Error.Message = err.Error()
		return nil, &errResp
	}

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	client := defaultClient
	resp, err := client.Do(req)
	if err != nil {
		logger.Error("error sending request: ", err)
		var errResp ErrorResponse
		errResp.Error.Code = "JSON_MARSHAL_ERROR"
		errResp.Error.Message = err.Error()
		return nil, &errResp
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {

		}
	}(resp.Body)

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		logger.Error("error response: ", resp.Status)
		var errResp ErrorResponse
		errResp.Error.Code = fmt.Sprintf("%d", resp.StatusCode)
		errResp.Error.Message = resp.Status
		return nil, &errResp
	}

	var successResp CommonResponse
	if err := json.NewDecoder(resp.Body).Decode(&successResp); err != nil {
		logger.Error("error decoding response: ", err)
		var errResp ErrorResponse
		errResp.Error.Code = "JSON_MARSHAL_ERROR"
		errResp.Error.Message = err.Error()
		return nil, &errResp
	}

	return &successResp, nil
}
