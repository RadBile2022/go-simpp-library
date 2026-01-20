package response

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"

	"github.com/dev-digitalproject/go-simpp-library/value_object/v1/handling"
	"github.com/dev-digitalproject/go-simpp-library/value_object/v1/utils/types"
	"github.com/getsentry/sentry-go"
)

var reportedCodes = types.NewSet(
	http.StatusInternalServerError,
	http.StatusBadGateway,
	http.StatusRequestTimeout,
	http.StatusServiceUnavailable,
	http.StatusGatewayTimeout,
	http.StatusTooManyRequests,
)

func Error(ctx context.Context, err error, w http.ResponseWriter) {
	if err == nil {
		return
	}

	var res Response
	clientErr, isClientErr := err.(handling.ClientError)

	timeoutRes := Response{
		Meta: ResponseMeta{
			Message:   "Request timeout. Please try again.",
			Code:      http.StatusRequestTimeout,
			ErrorCode: handling.ERR_REQUEST_TIMEOUT,
		},
	}

	if errors.Is(err, context.DeadlineExceeded) {
		res = timeoutRes
	} else if os.IsTimeout(err) {
		res = timeoutRes
	} else if isClientErr {
		res = Response{
			Meta: ResponseMeta{
				Message:   clientErr.GetMessage(),
				Code:      clientErr.GetStatus(),
				ErrorCode: clientErr.GetErrorCode(),
			},
		}
	} else {
		slog.Error("http error occurred", slog.String("error", err.Error()))
		res = Response{
			Meta: ResponseMeta{
				Message:   "Internal server error",
				Code:      http.StatusInternalServerError,
				ErrorCode: handling.ERR_INTERNAL_SERVER_ERROR,
			},
		}
	}

	if reportedCodes.Contains(res.Meta.Code) {
		slog.Error("500 error detected")
		slog.Error("reporting error to sentry", slog.String("error", err.Error()))
		sentryHub := sentry.GetHubFromContext(ctx)
		if sentryHub != nil {
			sentryHub.CaptureException(err)
		}
	}

	Json(res, res.Meta.Code, w)
}

func Success(msg string, w http.ResponseWriter) {
	response := Response{
		Data: nil,
		Meta: ResponseMeta{
			Message: msg,
			Code:    http.StatusOK,
		},
	}
	Json(response, http.StatusOK, w)
}

func SuccessCreate(msg, dataName string, data any, w http.ResponseWriter) {
	response := Response{
		Data: map[string]any{
			dataName: data,
		},
		Meta: ResponseMeta{
			Message: msg,
			Code:    http.StatusCreated,
		},
	}
	Json(response, http.StatusCreated, w)
}

func SuccessDataPaginate(msg, dataName string, data any, page *Page, w http.ResponseWriter) {
	response := PaginationResponse{
		Data: map[string]any{
			dataName: data,
		},
		Meta: ResponseMeta{
			Message: msg,
			Code:    http.StatusOK,
		},
		Page: Page{
			Limit:       page.Limit,
			TotalPage:   page.TotalPage,
			TotalData:   page.TotalData,
			CurrentPage: page.CurrentPage,
		},
	}
	Json(response, http.StatusOK, w)
}

func SuccessData(msg, dataName string, data any, w http.ResponseWriter) {
	response := Response{
		Data: map[string]any{
			dataName: data,
		},
		Meta: ResponseMeta{
			Message: msg,
			Code:    http.StatusOK,
		},
	}

	Json(response, http.StatusOK, w)
}
