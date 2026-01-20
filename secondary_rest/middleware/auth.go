package middleware

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/dev-digitalproject/go-simpp-library/entity"
	"github.com/dev-digitalproject/go-simpp-library/enum"
	"github.com/dev-digitalproject/go-simpp-library/pkg/rbac/permission"
	"github.com/dev-digitalproject/go-simpp-library/secondary_rest"
	"github.com/dev-digitalproject/go-simpp-library/value_object/v1/dto/response"
	"github.com/dev-digitalproject/go-simpp-library/value_object/v1/handling"
	"github.com/dev-digitalproject/go-simpp-library/value_object/v1/utils/convert"
	"github.com/dgrijalva/jwt-go"
	"github.com/redis/go-redis/v9"

	"github.com/google/uuid"
	"github.com/spf13/viper"
)

type payloadType int

const (
	PayloadTypeAccess payloadType = iota
	PayloadTypeRefresh
)

type Payload struct {
	ID          uint        `json:"id"`
	Role        string      `json:"role"`
	Permissions string      `json:"permission_mask"`
	SessionID   string      `json:"sid"`
	InstituteID uuid.UUID   `json:"institute_id"`
	Type        payloadType `json:"type"`
	jwt.StandardClaims
}

type contextKey string

const (
	authUserKey contextKey = "authenticated_user"
	proxykey    contextKey = "proxy_info"
)

func Authentication(redis *redis.Client) func(next http.Handler) http.Handler {
	fetchUserFavoriteTopics := func(ctx context.Context, authService secondary_rest.AuthService, user *entity.User) error {
		// Check no data cache
		noDataCacheKey := "user_favorite_topic:no_data:claim:" + convert.UintToStr(user.ID)
		noDataCache := redis.Exists(ctx, noDataCacheKey).Val()
		if noDataCache > 0 {
			slog.Debug("No favorite topics cache hit", "key", noDataCacheKey)
			return nil
		}

		cacheKey := "user_favorite_topic:claim:" + convert.UintToStr(user.ID)
		topicsStr, _ := redis.SMembers(ctx, cacheKey).Result()
		if len(topicsStr) > 0 {
			slog.Debug("Cache hit", "key", cacheKey)
			for idx, topic := range topicsStr {
				user.FavoriteTopics = append(user.FavoriteTopics, &entity.UserFavoriteTopic{
					UserID:    user.ID,
					TopicID:   topic,
					TopicType: enum.UserFavoriteTopicTypeClaim,
					Order:     idx + 1,
				})
			}
		}

		if len(user.FavoriteTopics) == 0 {
			slog.Debug("Cache miss", "key", cacheKey)
			favTopics, err := authService.GetUserFavoriteTopics(ctx, &entity.UserFavoriteTopic{
				UserID:    user.ID,
				TopicType: enum.UserFavoriteTopicTypeClaim,
			})
			if err != nil {
				return err
			}
			user.FavoriteTopics = favTopics
		}

		if len(user.FavoriteTopics) > 0 {
			user.FavoriteTopicsMap = make(map[string]*entity.UserFavoriteTopic)
			user.FavoriteTopicTypesMap = make(map[enum.UserFavoriteTopicType][]*entity.UserFavoriteTopic)
			for _, topic := range user.FavoriteTopics {
				user.FavoriteTopicsMap[topic.TopicID] = topic
				user.FavoriteTopicTypesMap[topic.TopicType] = append(user.FavoriteTopicTypesMap[topic.TopicType], topic)
			}
		}

		return nil
	}

	fetchUserInfo := func(ctx context.Context, authService secondary_rest.AuthService, claims *Payload) (*entity.User, error) {
		var user *entity.User

		cacheKey := "user_me:" + convert.UintToStr(claims.ID)
		cacheData, err := redis.Get(ctx, cacheKey).Result()
		if err == nil && cacheData != "" {
			user = &entity.User{}
			err = json.Unmarshal([]byte(cacheData), user)
			if err == nil {
				slog.Debug("Cache hit", "key", cacheKey)
				return user, nil
			}
		} else {
			user = &entity.User{
				ID: claims.ID,
			}
		}

		hasReadUserPerm := permission.
			NewFromStr(claims.Permissions).
			HasAll(permission.ReadUser)

		if hasReadUserPerm {
			user, err = authService.FindUserByID(claims.ID)
		} else {
			err = authService.GetMe(user)
		}
		if err != nil {
			return nil, err
		}

		user.Permissions = claims.Permissions
		user.InstituteID = claims.InstituteID

		slog.Debug("Cache miss", "key", cacheKey)
		cacheRaw, _ := json.Marshal(user)
		if cacheRaw != nil {
			_ = redis.Set(ctx, cacheKey, string(cacheRaw), 10*time.Minute)
		}

		return user, nil
	}

	return func(next http.Handler) http.Handler {
		fn := func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()

			bearerToken, err := parseBearerToken(r)
			if err != nil {
				response.Error(ctx, err, w)
				return
			}

			claims, err := validateToken(bearerToken)
			if err != nil {
				response.Error(ctx, err, w)
				return
			}

			proxy := entity.ProxyRequestInfo{
				Authorization: r.Header.Get("authorization"),
				UserAgent:     r.UserAgent(),
				RemoteIP:      r.RemoteAddr,
				Endpoint:      r.URL.Path,
			}

			authService := secondary_rest.NewAuthService(&proxy)

			user, err := fetchUserInfo(ctx, authService, claims)
			if err != nil {
				response.Error(ctx, err, w)
				return
			}

			err = fetchUserFavoriteTopics(ctx, authService, user)
			if err != nil {
				response.Error(ctx, err, w)
				return
			}

			ctx = AddUserToContext(ctx, user)
			ctx = AddProxyInfoToContext(ctx, proxy)

			next.ServeHTTP(w, r.WithContext(ctx))
		}
		return http.HandlerFunc(fn)
	}
}

var jwtKey []byte

func getJWTKeyFunc() jwt.Keyfunc {
	if jwtKey != nil {
		return func(t *jwt.Token) (any, error) {
			return jwtKey, nil
		}
	}

	jwtKeyStr := viper.GetString("JWT_KEY")
	if jwtKeyStr != "" {
		jwtKey = []byte(jwtKeyStr)
	}

	return func(t *jwt.Token) (any, error) {
		return []byte(jwtKeyStr), nil
	}
}

func parseBearerToken(r *http.Request) (string, error) {
	bearerToken := r.Header.Get("Authorization")
	if bearerToken == "" {
		return "", handling.NewHttpError401(nil)
	}

	var tokenString string
	if len(strings.Split(bearerToken, " ")) == 2 {
		tokenString = strings.Split(bearerToken, " ")[1]
	}
	return tokenString, nil
}

func validateToken(tokenStr string) (*Payload, error) {
	claims := &Payload{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, getJWTKeyFunc())

	if err != nil || !token.Valid {
		return nil, handling.NewHttpError401(err)
	}

	if claims.SessionID == "" || claims.Type != PayloadTypeAccess {
		return nil, handling.NewHttpError401(err)
	}

	return claims, nil
}

func AddProxyInfoToContext(ctx context.Context, proxyInfo entity.ProxyRequestInfo) context.Context {
	return context.WithValue(ctx, proxykey, proxyInfo)
}

func AddUserToContext(ctx context.Context, e *entity.User) context.Context {
	return context.WithValue(ctx, authUserKey, *e)
}

func GetProxyInfoFromContext(ctx context.Context) (*entity.ProxyRequestInfo, error) {
	proxy, ok := ctx.Value(proxykey).(entity.ProxyRequestInfo)
	if !ok {
		return nil, handling.NewHttpError401(nil)
	}
	return &proxy, nil
}

func GetUserFromContext(ctx context.Context) (*entity.User, error) {
	user, ok := ctx.Value(authUserKey).(entity.User)
	if !ok {
		return nil, handling.NewHttpError401(nil)
	}
	return &user, nil
}

func ForceSetFakeSystemUserToContext(ctx context.Context) context.Context {
	fakeSystemUser := &entity.User{
		ID:          0,
		Fullname:    "SIMPP System User",
		Permissions: permission.New().Grant(permission.SuperAdmin).String(),
	}
	return AddUserToContext(ctx, fakeSystemUser)
}
