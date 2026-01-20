package validator

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"reflect"
	"slices"
	"strings"

	"github.com/dev-digitalproject/go-simpp-library/value_object/v1/dto/response"
	"github.com/dev-digitalproject/go-simpp-library/value_object/v1/handling"
	"github.com/dev-digitalproject/go-simpp-library/value_object/v1/utils/constant"
)

func DecodeFormData(w http.ResponseWriter, r *http.Request, fileNames []string) error {
	for _, field := range fileNames {
		uploadedFile, fileHeader, err := r.FormFile(field)
		if err != nil {
			return handling.NewHttpError(err, http.StatusBadRequest, fmt.Sprintf("field %s is required or it's not a file", field), handling.ERR_INVALID_FILE_FORMAT)
		}
		if !slices.Contains(constant.ValidFileUploadTypes, fileHeader.Header.Get("Content-Type")) {
			return handling.NewHttpError(nil, http.StatusBadRequest, fmt.Sprintf("file: %s format is not supported", field), handling.ERR_INVALID_FILE_FORMAT)
		}
		defer func(file multipart.File) {
			err := file.Close()
			if err != nil {
				response.Error(r.Context(), err, w)
			}
		}(uploadedFile)
	}

	return nil
}

// DecodeValidate is a function that combine decode from json body to struct and validate struct
func DecodeValidate(b io.ReadCloser, v any) error {
	if err := Decode(b, v); err != nil {
		return err
	}

	if err := Validate(v); err != nil {
		return err
	}
	return nil
}

// Decode is a function to decode json body to struct
func Decode(b io.ReadCloser, v any) error {
	defer b.Close()

	err := json.NewDecoder(b).Decode(v)

	if err != nil {
		slog.Error("error decode json 'Decode : validator.go'", "err", err)
		if strings.Contains(err.Error(), "invalid UUID") {
			return handling.NewHttpError(err, http.StatusBadRequest, "field must uuid", handling.ERR_JSON_BODY)
		}
		return handling.NewHttpError(err, http.StatusBadRequest, "request body is invalid", handling.ERR_JSON_BODY)
	}
	return nil
}

// Validate is a function to validate request body usually from json or struct after decode
func Validate(v any) error {
	// cond using for saving conditional from master
	//
	cond := make(map[string]string)

	// reflect.ValueOf(v) ex. = &{BBQ Set submit BBQsf [0xc0000be000 0xc0000be060]}
	// this is can pointer or not, to validate read the first validation in validateRecursive
	//
	return validateRecursive(reflect.ValueOf(v), reflect.Value{}, "", cond)
}
