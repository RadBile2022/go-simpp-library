package digisign

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
)

type SignDocumentJSONFile struct {
	// Email of Admin partner (registered on Digisign)
	UserID string `json:"userid"`

	// Partner DocumentID, must be unique
	DocumentID string `json:"document_id"`

	// User email will sign the document
	EmailUser string `json:"email_user"`

	/**
	 * (optional)
	 * If true, the user only can view the document.
	 * If false, or this field not exists then the user can view and sign the document.
	 */
	ViewOnly bool `json:"view_only"`
}

type SignDocumentJSONField struct {
	JSONFile SignDocumentJSONFile `json:"JSONFile"`
}

type SignDocument struct {
	JSONField SignDocumentJSONField `json:"jsonfield"`

	Response *signDocumentJSONFieldResponse
}

func (e *SignDocument) ToFormData(client *DigisignClient, v io.Writer) (string, error) {
	e.JSONField.JSONFile.UserID = client.partnerId

	jsonField, err := json.Marshal(e.JSONField)
	if err != nil {
		return "", err
	}

	mw := multipart.NewWriter(v)

	err = mw.WriteField("jsonfield", string(jsonField))
	if err != nil {
		return "", err
	}

	if err = mw.Close(); err != nil {
		return "", errors.New("failed to close multipart writer")
	}

	return mw.FormDataContentType(), nil
}

type signDocumentJSONFieldResponse struct {
	Result string `json:"result"`
	Link   string `json:"link"`
	Notif  string `json:"notif"`
}

// This API used to get link Sign Page
func (d *DigisignClient) SignDocument(ctx context.Context, e *SignDocument) error {
	slog.Debug("DigisignClient.SignDocument was called")

	var result signDocumentJSONFieldResponse
	err := d.apiRequest(ctx, "/gen/genSignPage.html", e, &result)
	if err != nil {
		return err
	}

	if result.Result == "00" {
		e.Response = &result
		return nil
	}

	return fmt.Errorf("digisign:%s:%s", result.Result, result.Notif)
}
