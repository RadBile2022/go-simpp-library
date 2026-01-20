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

type DownloadFileJSONFile struct {
	// Partner email that registered on Digisign
	UserID string `json:"userid"`

	// Partner DocumentID that want to download
	DocumentID string `json:"document_id"`
}

type DownloadFileJSONField struct {
	JSONFile DownloadFileJSONFile `json:"JSONFile"`
}

type DownloadFile struct {
	JSONField DownloadFileJSONField `json:"jsonfield"`
}

type DownloadFileStream struct {
	*DownloadFile
	Response any
}

func (e *DownloadFileStream) ToFormData(client *DigisignClient, v io.Writer) (string, error) {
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

type DownloadFileB64 struct {
	*DownloadFile
	Response *downloadFileB64JSONFIELDResponse
}

func (e *DownloadFileB64) ToFormData(client *DigisignClient, v io.Writer) (string, error) {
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

type downloadFileB64JSONFIELDResponse struct {
	Result string `json:"result"`
	Notif  string `json:"notif"`
	File   string `json:"file"`
}

// This API used to download document that has been signed by the user.
func (d *DigisignClient) DownloadFile(ctx context.Context, e *DownloadFileStream) error {
	slog.Debug("DigisignClient.DownloadFilesRisalahRapat was called")

	// var reqBody bytes.Buffer
	// contentType, err := e.ToFormData(d, &reqBody)
	// if err != nil {
	// 	return err
	// }
	//
	// reqUrl := fmt.Sprintf("%s/%s", strings.TrimSuffix(d.apiUrl, "/"), strings.TrimPrefix("DWMITRA.html", "/"))
	// req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqUrl, &reqBody)
	// if err != nil {
	// 	return err
	// }
	//
	// req.Header.Set("Content-Type", contentType)
	// req.Header.Set("Accept", "application/json")
	// req.Header.Set("Authorization", "Bearer "+d.secretToken)
	//
	// res, err := d.httpClient.Do(req)
	// if err != nil {
	// 	return err
	// }
	// defer res.Body.Close()

	return errors.New("not implemented")
}

// This API used to download document that has been signed by the user
// The document will be in Base64 format
func (d *DigisignClient) DownloadFileBase64(ctx context.Context, e *DownloadFileB64) error {
	slog.Debug("DigisignClient.DownloadFileBase64 was called")

	var result downloadFileB64JSONFIELDResponse
	err := d.apiRequest(ctx, "/DWMITRA64.html", e, &result)
	if err != nil {
		return err
	}

	if result.Result == "00" {
		e.Response = &result
		return nil
	}

	return fmt.Errorf("digisign:%s:%s", result.Result, result.Notif)
}
