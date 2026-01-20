package rbac

import (
	"net/http"

	"github.com/dev-digitalproject/go-simpp-library/entity"
	"github.com/dev-digitalproject/go-simpp-library/secondary_rest/middleware"
	"github.com/dev-digitalproject/go-simpp-library/value_object/v1/dto/response"
	"github.com/dev-digitalproject/go-simpp-library/value_object/v1/handling"
)

type permissionOption func(user *entity.User) bool

func MustHasAll(bitIndices ...int) permissionOption {
	return func(user *entity.User) bool {
		return user.Can(bitIndices...)
	}
}

func MustHasOneOf(bitIndices ...int) permissionOption {
	return func(user *entity.User) bool {
		return user.MaybeCan(bitIndices...)
	}
}

func MustSuperAdmin() permissionOption {
	return func(user *entity.User) bool {
		return user.IsSuperAdmin()
	}
}

func WithPermission(opts ...permissionOption) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		fn := func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			user, err := middleware.GetUserFromContext(ctx)
			if err != nil {
				response.Error(
					ctx,
					handling.NewHttpError401(err),
					w,
				)
				return
			}

			if user.IsSuperAdmin() {
				next.ServeHTTP(w, r)
				return
			}

			if len(opts) > 0 {
				allowed := false
				for _, opt := range opts {
					if opt(user) {
						allowed = true
						break
					}
				}
				if !allowed {
					response.Error(ctx, handling.NewHttpError403(err), w)
					return
				}
			}

			next.ServeHTTP(w, r)
		}
		return http.HandlerFunc(fn)
	}
}
