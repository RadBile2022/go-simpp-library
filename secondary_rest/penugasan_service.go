package secondary_rest

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/dev-digitalproject/go-simpp-library/entity"
	"github.com/spf13/viper"
)

type PenugasanService interface {
	GetProjectTypeByID(ctx context.Context, e *entity.ProjectType) error
}

func NewPenugasanService(proxy *entity.ProxyRequestInfo) PenugasanService {
	url := viper.GetString("PENUGASAN_SERVICE_URL")

	if url == "" {
		log.Fatal("PENUGASAN_SERVICE_URL is not set")
	}

	return &secondaryService{
		BaseURL: url,
		proxy:   proxy,
		role:    intServiceRoleProxy,

		httpClient: DefaultHttpClient(),
	}
}

func (s *secondaryService) GetProjectTypeByID(ctx context.Context, e *entity.ProjectType) error {
	res, err := s.apiRequest(ctx, http.MethodGet, fmt.Sprintf("/project_types/%d", e.ID), nil)
	if err != nil {
		return err
	}

	result := Response{Data: &ProjectTypeResponse{ProjectType: e}}
	if err = toDTO(res.Body, &result); err != nil {
		return err
	}

	return nil
}
