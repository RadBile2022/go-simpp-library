package secondary_rest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/dev-digitalproject/go-simpp-library/value_object/v1/handling"
)

func DefaultHttpClient() *http.Client {
	return &http.Client{
		Timeout: 20 * time.Second,
	}
}

func (s *secondaryService) apiRequest(ctx context.Context, method string, url string, data any) (*http.Response, error) {
	slog.Debug("secondaryService.apiRequest was called", slog.String("method", method), slog.String("url", url), slog.String("role", string(s.role)))
	var err error

	defer func() {
		if r := recover(); r != nil {
			slog.Error("Recovered in apiRequest", r)
			debug.PrintStack()
		}
	}()

	authorization := s.getToken(ctx)

	var req *http.Request

	if !strings.HasPrefix(url, "/") {
		url = "/" + url
	}
	reqUrl := s.BaseURL + url

	if data != nil {
		jsonB, err := json.Marshal(data)
		if err != nil {
			return nil, handling.NewHttpError500(fmt.Errorf("failed to marshal body: %w", err))
		}
		req, err = http.NewRequestWithContext(ctx, method, reqUrl, bytes.NewReader(jsonB))
		if err != nil {
			return nil, handling.NewHttpError500(fmt.Errorf("failed to create request: %w", err))
		}
	} else {
		req, err = http.NewRequestWithContext(ctx, method, reqUrl, nil)
		if err != nil {
			return nil, handling.NewHttpError500(fmt.Errorf("failed to create request: %w", err))
		}
	}

	if s.role == intServiceRoleProxy && s.proxy != nil {
		req.Header.Add("User-Agent", s.proxy.UserAgent)
		req.Header.Add("X-Forwarded-For", s.proxy.RemoteIP)
	}

	if data != nil {
		req.Header.Add("Content-Type", "application/json") // If sending JSON data
	}
	if authorization != "" {
		req.Header.Add("Authorization", authorization)
	}

	res, err := s.httpClient.Do(req)
	if err != nil {
		return nil, handling.NewHttpError(err, http.StatusServiceUnavailable, http.StatusText(http.StatusServiceUnavailable), handling.ERR_UNKNOWN)
	}

	if res.StatusCode < 300 {
		return res, nil
	}

	result := Response{}
	if err = toDTO(res.Body, &result); err != nil {
		return nil, handling.NewHttpError500(err)
	}

	return nil, handling.NewHttpError(nil, result.Meta.Code, result.Meta.Message, result.Meta.ErrorCode)
}
