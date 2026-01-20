package digisign

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
)

type DigisignReqBody interface {
	ToFormData(client *DigisignClient, v io.Writer) (string, error)
}

type baseResponse struct {
	Data any `json:"JSONFile"`
}

func (d *DigisignClient) apiRequest(ctx context.Context, endpoint string, body DigisignReqBody, result any) error {
	slog.Debug("DigisignClient.apiRequest was called")

	var reqBody bytes.Buffer
	contentType, err := body.ToFormData(d, &reqBody)
	if err != nil {
		return err
	}

	reqUrl := fmt.Sprintf("%s/%s", strings.TrimSuffix(d.apiUrl, "/"), strings.TrimPrefix(endpoint, "/"))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqUrl, &reqBody)
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+d.secretToken)

	res, err := d.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		if res.StatusCode == http.StatusServiceUnavailable {
			return fmt.Errorf("digisign:%s:%s", "503", "Mohon maaf, Sistem Tanda Tangan Digital sedang dalam gangguan, mohon tunggu kembali nanti.")
		}
		return fmt.Errorf("request failed: %s", res.Status)
	}

	resBuff, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	resStr := string(resBuff)

	if strings.Contains(resStr, "JSONFile") {
		v := baseResponse{
			Data: result,
		}
		err = json.Unmarshal(resBuff, &v)
	} else {
		err = json.Unmarshal(resBuff, result)
	}

	if err != nil {
		return fmt.Errorf("failed to unmarshal response: %w", err)
	}

	return nil
}
