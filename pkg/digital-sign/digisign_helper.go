package digitalsign

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"github.com/avast/retry-go/v4"
	"github.com/dev-digitalproject/go-simpp-library/entity"
	"github.com/dev-digitalproject/go-simpp-library/pkg/digital-sign/digisign"
	"github.com/dev-digitalproject/go-simpp-library/pkg/integration_log"
	"github.com/dev-digitalproject/go-simpp-library/secondary_rest/middleware"
	"github.com/dev-digitalproject/go-simpp-library/value_object/v1/handling"
	"github.com/spf13/viper"
)

func IsDigisignClient(v any) *digisign.DigisignClient {
	client, ok := v.(*digisign.DigisignClient)
	if !ok {
		client = nil
	}
	return client
}

func (d *digisignProvider) sendDoc(ctx context.Context, account *entity.UserDigitalSign, doc *entity.SuratDigitalSign, payload *digisign.SendDocument) error {
	slog.Debug("digisignProvider.sendDoc was called")

	if viper.GetBool("DISABLED_DIGITAL_SIGN") {
		return nil
	}

	if payload == nil {
		return handling.NewHttpError500(errors.New("payload is empty"))
	}

	logEntry := integration_log.Entry{
		ActionType: "digisign.send_doc",
		UserID:     account.UserID,
		Timestamp:  time.Now(),
		Provider:   d.GetProviderCode(),
		Request:    payload.JSONField,
		Response:   nil,
	}
	defer func() {
		d.logger.Log(ctx, logEntry)
	}()

	fn := func() error {
		err := d.client.SendDocument(ctx, payload)
		if err != nil {
			res, err := transError(err, d.GetProviderCode())
			if err != nil {
				logEntry.Response = map[string]any{
					"error":   "send document to digisign failed",
					"message": err.Error(),
				}
				return retry.Unrecoverable(err)
			}

			logEntry.Response = map[string]any{
				"error":   res.Code,
				"message": res.Desc,
			}

			switch res.Code {
			case "FE": // Doc format must be PDF
				fallthrough
			case "08": // Empty redirect URL
				fallthrough
			case "05": // Empty data or Invalid data
				fallthrough
			case "28": // Invalid request body
				return retry.Unrecoverable(handling.NewHttpError500(errors.New("Digisign error: " + res.Desc)))
			case "17": // Document ID is already used // Regenerate the document ID, and retry
				doc.ProviderIdentifierID = d.client.GenerateDocID(string(doc.DocumentCode))
				payload.JSONField.JSONFile.DocumentID = doc.ProviderIdentifierID
				return errors.New("document ID is already used, regenerate the document ID")
			case "91": // Digisign system timeout, retry
				return errors.New("digisign system timeout, retry")

				// The following cases are commented out because they are not used, or just fallthrough to the default case
				// case "61": // Partner balance is insufficient
				// case "03": // Sign coordinate is invalid
			}

			return retry.Unrecoverable(handling.NewHttpError(nil, http.StatusBadRequest, res.Desc, handling.ERR_UNKNOWN))
		}

		return nil
	}

	err := retry.Do(
		fn,
		retry.Context(ctx),
		retry.Attempts(5),
		retry.LastErrorOnly(true),
	)
	if err != nil {
		slog.Error("failed to send document to digisign", slog.Any("error", err))
		return handling.NewHttpError(nil, http.StatusServiceUnavailable, fmt.Sprintf("Failed to send document to digisign, Digisign error: %v", err.Error()), handling.ERR_UNKNOWN)
	}

	logEntry.Response = payload.Response

	return nil
}

func (d *digisignProvider) onDocumentCallback(ctx context.Context, document digisign.DocumentCallback) error {
	slog.Debug("digisignProvider.OnDocumentCallback was called")

	docInfo := document.DocumentID.Parse()
	if docInfo == nil {
		return errors.New("invalid document ID")
	}

	supportedVersions := []string{"v1"}

	if !slices.Contains(supportedVersions, docInfo.Version) {
		return errors.New("document version not supported")
	}

	// TODO: Implement logger here?

	// TODO: should we handle the document.StatusDocument status here?

	h, ok := d.documentHandlers[docInfo.DocCode]
	if !ok {
		return errors.New("document handler not found")
	}

	account := &entity.UserDigitalSign{
		Email: document.EmailUser,
	}
	err := d.intAuthService.GetDigitalSignAccountByEmail(ctx, account)
	if err != nil {
		return err
	}

	reqInfo, _ := ctx.Value("request_info").(map[string]string)

	proxy := entity.ProxyRequestInfo{
		UserAgent: reqInfo["user_agent"],
		RemoteIP:  reqInfo["remote_ip"],
		Endpoint:  reqInfo["endpoint"],
	}

	ctx = middleware.AddProxyInfoToContext(ctx, proxy)
	ctx = middleware.AddUserToContext(ctx, account.User)

	doc := &entity.SuratDigitalSign{
		ProviderIdentifierID: document.DocumentID.String(),
	}

	err = h.OnDocumentCallback(ctx, account, doc)
	if err != nil {
		return err
	}

	return nil
}
