package util

import (
	"bytes"
	"io"
	"net/http"
	"time"

	"github.com/wishwaprabodha/AuthenticationService/internal/logger"
)

type HttpService struct {
	logger     logger.ILogger
	httpClient *http.Client
}

type IHttpService interface {
	Get(url string, headers map[string]string) (int, []byte, error)
	Post(url string, headers map[string]string, body []byte) (int, []byte, error)
}

func NewHttpService(logger logger.ILogger) IHttpService {
	httpClient := &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			DisableKeepAlives:   true,
			DisableCompression:  true,
			MaxIdleConns:        10,
			MaxIdleConnsPerHost: 10,
			IdleConnTimeout:     30 * time.Second,
			ForceAttemptHTTP2:   true,
		},
	}

	return &HttpService{
		logger:     logger,
		httpClient: httpClient,
	}
}

func (h HttpService) Get(url string, headers map[string]string) (int, []byte, error) {
	request, err := http.NewRequest("GET", url, nil)
	if err != nil {
		h.logger.Error("Failed to create GET request", err)
		return http.StatusInternalServerError, nil, err
	}

	for key, value := range headers {
		request.Header.Set(key, value)
	}

	response, responseErr := h.httpClient.Do(request)
	if responseErr != nil {
		h.logger.Error("Failed to make GET request", responseErr)
		return http.StatusInternalServerError, nil, responseErr
	}
	defer response.Body.Close()

	body, readErr := io.ReadAll(response.Body)
	if readErr != nil {
		h.logger.Error("Failed to read response body", readErr)
		return http.StatusInternalServerError, nil, readErr
	}
	if response.StatusCode != http.StatusOK {
		h.logger.Error("GET request failed", responseErr)
		return response.StatusCode, body, nil
	}
	h.logger.Info("GET request successful", map[string]interface{}{
		"url":    url,
		"status": response.StatusCode,
		"body":   string(body),
	})
	return response.StatusCode, body, nil
}

func (h HttpService) Post(url string, headers map[string]string, body []byte) (int, []byte, error) {
	request, err := http.NewRequest("POST", url, io.NopCloser(bytes.NewReader(body)))
	if err != nil {
		h.logger.Error("Failed to create POST request", err)
		return http.StatusInternalServerError, nil, err
	}

	for key, value := range headers {
		request.Header.Set(key, value)
	}

	response, responseErr := h.httpClient.Do(request)
	if responseErr != nil {
		h.logger.Error("Failed to make POST request", responseErr)
		return http.StatusInternalServerError, nil, responseErr
	}
	defer response.Body.Close()

	responseBody, readErr := io.ReadAll(response.Body)
	if readErr != nil {
		h.logger.Error("Failed to read response body", readErr)
		return http.StatusInternalServerError, nil, readErr
	}
	if response.StatusCode != http.StatusOK {
		h.logger.Error("POST request failed", responseErr)
		return response.StatusCode, responseBody, nil
	}
	h.logger.Info("POST request successful", map[string]interface{}{
		"url":    url,
		"status": response.StatusCode,
		"body":   string(responseBody),
	})
	return response.StatusCode, responseBody, nil
}
