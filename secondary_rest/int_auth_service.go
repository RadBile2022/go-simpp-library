package secondary_rest

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/dev-digitalproject/go-simpp-library/pkg/memostorage"
	"github.com/spf13/viper"
)

var integrationAuthService *secondaryService

func GetIntegrationAuthService() AuthService {
	if integrationAuthService == nil {
		return NewIntegrationAuthService(nil)
	}
	return integrationAuthService
}

func NewIntegrationAuthService(memo memostorage.MemoStorage) AuthService {
	url := viper.GetString("AUTH_SERVICE_URL")

	intAuthAccessKey := viper.GetString("INTEGRATION_AUTH_ACCESS_KEY")
	if intAuthAccessKey == "" {
		slog.Warn("INTEGRATION_AUTH_ACCESS_KEY is required")
	}

	intAuthSecretKey := viper.GetString("INTEGRATION_AUTH_SECRET_KEY")
	if intAuthSecretKey == "" {
		slog.Warn("INTEGRATION_AUTH_SECRET_KEY is required")
	}

	memoStorage := memo
	if memoStorage == nil {
		slog.Warn("storage is required")
		memoStorage = memostorage.NewMemoryStorage()
	}

	v := &secondaryService{
		BaseURL: url,
		role:    intServiceRoleIntegration,
		storage: memoStorage,

		httpClient: DefaultHttpClient(),

		intAccessKey: intAuthAccessKey,
		intSecretKey: intAuthSecretKey,
	}

	integrationAuthService = v

	return v
}

func (s *secondaryService) reqIntAccessToken(ctx context.Context) (string, error) {
	var (
		accessToken string
		err         error
	)

	accessToken, _ = s.storage.Get(ctx, memoTokenKey)
	if accessToken != "" {
		slog.Debug("Integration token found in storage")

		expiresIn, err := s.storage.ExpireTime(ctx, memoTokenKey)
		if err != nil {
			return "", err
		}
		s.intTokenExpire = time.Now().Unix() + int64(expiresIn.Seconds())
		s.intToken = &accessToken
		return accessToken, nil
	}

	slog.Debug("Integration token not found in storage, requesting new token", slog.String("access_key", s.intAccessKey))

	payload := map[string]any{
		"access_key": s.intAccessKey,
		"secret_key": s.intSecretKey,
	}

	jsonPayload, _ := json.Marshal(payload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.BaseURL+"/auths/integration/generate-token", bytes.NewBuffer(jsonPayload))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")

	res, err := s.httpClient.Do(req)
	if err != nil {
		return "", err
	}

	accessTokenRes := &integrationTokenResponse{}
	result := Response{Data: accessTokenRes}
	if err = toDTO(res.Body, &result); err != nil {
		return "", err
	}

	re, _ := result.Data.(*integrationTokenResponse)

	accessToken = re.AccessToken
	expiresIn := 4 * time.Minute

	s.intToken = &accessToken
	s.intTokenExpire = time.Now().Unix() + int64(expiresIn.Seconds())

	_ = s.storage.SaveE(ctx, memoTokenKey, accessToken, expiresIn)

	return accessToken, nil
}

func (s *secondaryService) getToken(ctx context.Context) string {
	slog.Debug("intService.getToken was called")

	if s.role == intServiceRoleIntegration {
		accessToken, err := s.reqIntAccessToken(ctx)
		if err != nil {
			slog.Warn("Failed to get integration token", slog.Any("error", err))
		}
		return `Bearer ` + accessToken
	}
	return s.proxy.Authorization
}
