package secondary_rest

import (
	"encoding/json"
	"errors"
	"io"

	"github.com/dev-digitalproject/go-simpp-library/entity"
)

type ResponseMeta struct {
	Message   string `json:"message"`
	Code      int    `json:"code"`
	ErrorCode string `json:"error_code,omitempty"`
}

type ResponsePagination struct {
	CurrentPage int   `json:"current_page"`
	TotalPages  int   `json:"total_page"`
	TotalData   int64 `json:"total_data"`
	Limit       int   `json:"limit"`
}

type Response struct {
	Data any                 `json:"data"`
	Page *ResponsePagination `json:"page,omitempty"`
	Meta ResponseMeta        `json:"meta"`
}

type SingleUserResponse struct {
	User *entity.User `json:"user"`
}

type UsersResponse struct {
	Users []*entity.User `json:"users"`
}

type GetMeResponse struct {
	Me *entity.User `json:"me"`
}

type FindUnitResponse struct {
	Unit *entity.Institute `json:"unit"`
}

type FindUnitByIDsResponse struct {
	Institutes []*entity.Institute `json:"institutes"`
}

type FindUnitsResponse struct {
	Units []*entity.Institute `json:"units"`
}

type ProjectTypeResponse struct {
	ProjectType *entity.ProjectType `json:"project_type"`
}

func toDTO[T any](b io.ReadCloser, v *T) error {
	defer b.Close()
	r, err := io.ReadAll(b)
	if err != nil {
		return errors.New("failed to read response body")
	}

	err = json.Unmarshal(r, v)
	if err != nil {
		return errors.New("failed to parsing json body 'toDTO : response.go'")
	}
	return nil
}

type integrationTokenResponse struct {
	AccessToken string `json:"token"`
}

type GetDigitalSignAccountResponse struct {
	Account *entity.UserDigitalSign `json:"account"`
}

type GetUserFavoriteTopicsResponse struct {
	Topics []*entity.UserFavoriteTopic `json:"topics"`
}
