package ctxinfo

import (
	"context"

	"github.com/dev-digitalproject/go-simpp-library/entity"
	"github.com/dev-digitalproject/go-simpp-library/secondary_rest"
	"github.com/dev-digitalproject/go-simpp-library/secondary_rest/middleware"
)

func GetContextInfo(ctx context.Context) (*entity.User, secondary_rest.AuthService, error) {
	user, err := middleware.GetUserFromContext(ctx)
	if err != nil {
		return nil, nil, err
	}

	proxy, err := middleware.GetProxyInfoFromContext(ctx)
	if err != nil {
		return nil, nil, err
	}

	authService := secondary_rest.NewAuthService(proxy)

	return user, authService, nil
}
