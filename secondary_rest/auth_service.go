package secondary_rest

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/dev-digitalproject/go-simpp-library/entity"
	"github.com/dev-digitalproject/go-simpp-library/pkg/memostorage"
	"github.com/dev-digitalproject/go-simpp-library/value_object/v1/handling"
	"github.com/spf13/viper"
)

type AuthService interface {
	GetMe(e *entity.User) error

	FindUserByID(uid uint) (*entity.User, error)
	FindUsersByIDs(e *entity.UsersIDs) ([]*entity.User, error)

	FindUnitByID(e *entity.Institute) error
	FindUnitByIDs(e *entity.InstituteIDs) ([]*entity.Institute, error)
	FindUnits(ctx context.Context, parentID string) ([]*entity.Institute, error)

	RequestOTP(ctx context.Context, e *entity.OTP) error
	VerifyOTP(ctx context.Context, e *entity.OTP) error
	VerifyUserPassword(ctx context.Context, e *entity.User) error
	// GetDigitalSignAccountByEmail(ctx context.Context, e *entity.UserDigitalSign) error

	GetDigitalSignAccountByEmail(ctx context.Context, e *entity.UserDigitalSign) error

	GetUserFavoriteTopics(ctx context.Context, e *entity.UserFavoriteTopic) ([]*entity.UserFavoriteTopic, error)
}

type intServiceRole string

const (
	// Role for integration API
	intServiceRoleIntegration intServiceRole = "integration"

	// Role for proxy API
	intServiceRoleProxy intServiceRole = "proxy"
)

const memoTokenKey = "int:auth:token"

type secondaryService struct {
	BaseURL string
	proxy   *entity.ProxyRequestInfo
	role    intServiceRole
	storage memostorage.MemoStorage

	httpClient *http.Client

	intAccessKey string
	intSecretKey string

	// Remember integration token
	intToken       *string
	intTokenExpire int64
}

func NewAuthService(proxy *entity.ProxyRequestInfo) AuthService {
	url := viper.GetString("AUTH_SERVICE_URL")

	if url == "" {
		log.Fatal("AUTH_SERVICE_URL is not set")
	}

	return &secondaryService{
		BaseURL: url,
		proxy:   proxy,
		role:    intServiceRoleProxy,

		httpClient: DefaultHttpClient(),
	}
}

// GetUserFavoriteTopics implements AuthService.
func (s *secondaryService) GetUserFavoriteTopics(ctx context.Context, e *entity.UserFavoriteTopic) ([]*entity.UserFavoriteTopic, error) {
	queries := make([]string, 0)
	if e.TopicType != "" {
		queries = append(queries, fmt.Sprintf("topic_type=%s", e.TopicType))
	}
	queryStr := strings.Join(queries, "&")

	res, err := s.apiRequest(ctx, http.MethodGet, "/user_favorite_topics?"+queryStr, nil)
	if err != nil {
		return nil, err
	}

	var topics []*entity.UserFavoriteTopic

	result := Response{Data: &GetUserFavoriteTopicsResponse{Topics: topics}}
	if err = toDTO(res.Body, &result); err != nil {
		return nil, err
	}

	re, _ := result.Data.(*GetUserFavoriteTopicsResponse)

	return re.Topics, nil
}

// GetDigitalSignAccountByEmail implements AuthService.
func (s *secondaryService) GetDigitalSignAccountByEmail(ctx context.Context, e *entity.UserDigitalSign) error {
	res, err := s.apiRequest(ctx, http.MethodGet, "/users/digital_sign/accounts/"+e.Email, nil)
	if err != nil {
		return err
	}

	result := Response{Data: &GetDigitalSignAccountResponse{Account: e}}
	if err = toDTO(res.Body, &result); err != nil {
		return err
	}

	return nil
}

func (s *secondaryService) FindUserByID(uid uint) (*entity.User, error) {
	res, err := s.apiRequest(context.TODO(), http.MethodGet, "/users/"+strconv.FormatUint(uint64(uid), 10), nil)
	if err != nil {
		return nil, err
	}

	var user *entity.User
	result := Response{Data: &SingleUserResponse{User: user}}
	if err = toDTO(res.Body, &result); err != nil {
		return nil, err
	}

	re, _ := result.Data.(*SingleUserResponse)
	return re.User, nil
}

func (s *secondaryService) FindUsersByIDs(e *entity.UsersIDs) ([]*entity.User, error) {
	if e == nil {
		return nil, fmt.Errorf("input parameter is nil")
	}

	res, err := s.apiRequest(context.TODO(), http.MethodPost, "/users/ids", e)
	if err != nil {
		return nil, err
	}

	var users []*entity.User
	result := Response{Data: &UsersResponse{Users: users}}
	if err = toDTO(res.Body, &result); err != nil {
		return nil, err
	}

	re, _ := result.Data.(*UsersResponse)
	return re.Users, nil
}

func (s *secondaryService) GetMe(e *entity.User) error {
	res, err := s.apiRequest(context.TODO(), http.MethodPost, "/auths/me", nil)
	if err != nil {
		return err
	}

	result := Response{Data: &GetMeResponse{Me: e}}
	if err = toDTO(res.Body, &result); err != nil {
		return handling.NewHttpError401(err)
	}

	return nil
}

func (s *secondaryService) FindUnitByID(e *entity.Institute) error {
	res, err := s.apiRequest(context.TODO(), http.MethodGet, fmt.Sprintf("/institutes/%s", e.ID.String()), nil)
	if err != nil {
		return handling.NewHttpError404(err, fmt.Sprintf("unit/institute dengan id %s tidak ditemukan", e.ID.String()))
	}

	result := Response{Data: &FindUnitResponse{Unit: e}}
	if err = toDTO(res.Body, &result); err != nil {
		return handling.NewHttpError404(err, fmt.Sprintf("unit/institute dengan id %s tidak ditemukan", e.ID.String()))
	}

	return nil
}

func (s *secondaryService) FindUnitByIDs(e *entity.InstituteIDs) ([]*entity.Institute, error) {
	var units []*entity.Institute

	if e == nil {
		return units, nil
	}

	res, err := s.apiRequest(context.TODO(), http.MethodPost, "/institutes/find-by-ids", e)
	if err != nil {
		return units, nil
	}
	result := Response{Data: &FindUnitByIDsResponse{Institutes: units}}
	if err = toDTO(res.Body, &result); err != nil {
		return units, nil
	}

	re, _ := result.Data.(*FindUnitByIDsResponse)
	return re.Institutes, nil
}

func (s *secondaryService) FindUnits(ctx context.Context, parentID string) ([]*entity.Institute, error) {
	maxLevel := 0
	// Spesial workaround for spesific unit ID (Direktorat Distribusi)
	if parentID == "18b9c8d5-15ae-4d2e-b907-81a2c86ca95f" {
		maxLevel = 1
	}

	var units []*entity.Institute

	if s.storage != nil {
		cacheRaw, err := s.storage.Get(ctx, "institutes:"+parentID)
		if err == nil && cacheRaw != "" {
			err = json.Unmarshal([]byte(cacheRaw), &units)
			if err == nil {
				return units, nil
			}
		}
	}

	url := fmt.Sprintf("/institutes/%s/units?limit=100&max_level=%d", parentID, maxLevel)
	res, err := s.apiRequest(ctx, http.MethodGet, url, nil)
	if err != nil {
		return units, nil
	}

	result := Response{Data: &FindUnitsResponse{Units: units}}
	if err = toDTO(res.Body, &result); err != nil {
		return units, nil
	}

	re, _ := result.Data.(*FindUnitsResponse)

	if s.storage != nil {
		cacheRaw, err := json.Marshal(re.Units)
		if err == nil {
			_ = s.storage.SaveE(ctx, "institutes:"+parentID, string(cacheRaw), 24*time.Hour)
		}
	}

	return re.Units, nil
}

func (s *secondaryService) RequestOTP(ctx context.Context, e *entity.OTP) error {
	if e.Code != "" {
		e.Code = ""
	}

	res, err := s.apiRequest(ctx, http.MethodPost, "/otp/request", e)
	if err != nil {
		return err
	}

	result := Response{}
	if err = toDTO(res.Body, &result); err != nil {
		return err
	}

	return nil
}

func (s *secondaryService) VerifyOTP(ctx context.Context, e *entity.OTP) error {
	res, err := s.apiRequest(ctx, http.MethodPost, "/otp/verify", e)
	if err != nil {
		return err
	}

	result := Response{}
	if err = toDTO(res.Body, &result); err != nil {
		return err
	}

	return nil
}

func (s *secondaryService) VerifyUserPassword(ctx context.Context, e *entity.User) error {
	reqBody := map[string]string{
		"password": e.Password,
	}

	res, err := s.apiRequest(ctx, http.MethodPost, "/auths/verify-user-password", reqBody)
	if err != nil {
		return err
	}

	result := Response{}
	if err = toDTO(res.Body, &result); err != nil {
		return err
	}

	return nil
}
