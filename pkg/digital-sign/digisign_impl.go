package digitalsign

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/dev-digitalproject/go-simpp-library/entity"
	"github.com/dev-digitalproject/go-simpp-library/enum"
	"github.com/dev-digitalproject/go-simpp-library/pkg/digital-sign/digisign"
	"github.com/dev-digitalproject/go-simpp-library/pkg/integration_log"
	"github.com/dev-digitalproject/go-simpp-library/pkg/webhook"
	"github.com/dev-digitalproject/go-simpp-library/secondary_rest"
	"github.com/dev-digitalproject/go-simpp-library/value_object/v1/handling"
	"github.com/dev-digitalproject/go-simpp-library/value_object/v1/utils/convert"
	"github.com/spf13/viper"
)

func NewDigisign(client *digisign.DigisignClient, logger *integration_log.Logger) *digisignProvider {
	viper.SetDefault("DISABLED_DIGITAL_SIGN", false)
	viper.SetDefault("DISABLED_EMETERAI", false)
	viper.SetDefault("ALWAYS_ONE_EMETERAI", false)

	d := &digisignProvider{
		client:             client,
		activationHandlers: make(map[string]ProviderActivationCallbackHandler),
		documentHandlers:   make(map[string]ProviderDocumentCallbackHandler),

		intAuthService: secondary_rest.GetIntegrationAuthService(),

		logger: logger,
	}

	client.SetOnDocumentCallback(d.onDocumentCallback)

	return d
}

type digisignProvider struct {
	client             *digisign.DigisignClient
	activationHandlers map[string]ProviderActivationCallbackHandler
	documentHandlers   map[string]ProviderDocumentCallbackHandler

	// Caution: This service used to request to simpp-auth-service and act as a integration service.
	//
	// It's means that there is no user activity log in this service.
	//
	// If you want to integrate to simpp-auth-service as a proxy (log every user activities),
	// please use spesial.NewAuthService(proxy) instead
	intAuthService secondary_rest.AuthService

	logger *integration_log.Logger
}

// GetProviderClient implements Provider.
func (d *digisignProvider) GetProviderClient() any {
	return d.client
}

// HasSendOTP implements Provider.
func (d *digisignProvider) HasSendOTP() bool {
	return false
}

// HasDeleteDoc implements Provider.
func (d *digisignProvider) HasDeleteDoc() bool {
	return false
}

// GetProviderCode implements Provider.
func (d *digisignProvider) GetProviderCode() string {
	return d.client.Code
}

// HasCallback implements Provider.
func (d *digisignProvider) HasCallback() bool {
	return true
}

// SetupHttpWebhook implements Provider.
func (d *digisignProvider) SetupWebhook(ctx context.Context, webhookGateway webhook.WebhookGateway) {
	type webhookPayload struct {
		Message string `json:"msg"`
	}

	handler := func(event digisign.CallbackEventType) webhook.WebhookHandler {
		return func(ctx context.Context, data *webhook.WebhookData) error {
			slog.Debug("digisignProvider.OnWebhook was called")

			var payload webhookPayload

			err := json.Unmarshal([]byte(data.Payload), &payload)
			if err != nil {
				return fmt.Errorf("failed to unmarshal payload: %w", err)
			}

			callbackData := &digisign.CallbackData{
				Event:   event,
				Message: payload.Message,

				RequestPath:      data.Path,
				RequestUserAgent: data.RequestUserAgent,
				RequestIp:        data.RequestIp,
				RequestId:        data.RequestId,
			}

			switch event {
			case digisign.ActivationEvent:
				err = d.client.ActivationCallbackHandler(ctx, callbackData)
			case digisign.DocumentEvent:
				err = d.client.DocumentCallbackHandler(ctx, callbackData)
			default:
				err = nil
			}

			logEntry := integration_log.Entry{
				UserID:     0,
				ActionType: "webhook.digisign." + string(event),
				Provider:   d.GetProviderCode(),
				Timestamp:  time.Now(),

				Request:          callbackData,
				Response:         map[string]any{"status": "ok"},
				RequestIP:        data.RequestIp,
				RequestUserAgent: data.RequestUserAgent,
				RequestEndpoint:  data.Path,
			}

			if err != nil {
				logEntry.Response = err.Error()
			}

			d.logger.Log(ctx, logEntry)

			return err
		}
	}

	webhookGateway.
		RegisterPath("/digisign/document", handler(digisign.DocumentEvent))

	err := webhookGateway.Start()
	if err != nil {
		slog.Error("Failed to start webhook gateway", slog.Any("error", err))
		os.Exit(1)
	}
}

// SetupCallbackEvent implements Provider.
func (d *digisignProvider) SetupCallbackEvent(documentCode enum.DocumentTypeCode, h1 ProviderDocumentCallbackHandler, h2 ProviderActivationCallbackHandler) {
	if h1 != nil {
		d.documentHandlers[string(documentCode)] = h1
	}

	if h2 != nil {
		d.activationHandlers[string(documentCode)] = h2
	}
}

// SendDoc implements Provider.
func (d *digisignProvider) SendDoc(ctx context.Context, account *entity.UserDigitalSign, doc *entity.SuratDigitalSign) error {
	slog.Debug("digisignProvider.SendDoc was called")

	if account == nil || doc == nil {
		return handling.NewHttpError(nil, http.StatusBadRequest, "Account or document is empty", handling.ERR_UNKNOWN)
	}

	if doc.IsSent() {
		return handling.NewHttpError(nil, http.StatusBadRequest, "Document already sent", handling.ERR_UNKNOWN)
	}

	var err error

	if err = account.CheckAccountStatus(); err != nil {
		return handling.NewHttpError(nil, http.StatusBadRequest, err.Error(), handling.ERR_UNKNOWN)
	}

	if doc.FileDoc == nil {
		return handling.NewHttpError(nil, http.StatusBadRequest, "File is empty", handling.ERR_UNKNOWN)
	}

	doc.ProviderIdentifierID = d.client.GenerateDocID(string(doc.DocumentCode))

	signUsers := make([]*digisign.SignerUser, 0)
	signers := make([]*digisign.Signer, 0)
	for idx, x := range doc.SignerCoordinates {
		signerName := x.UserName
		signerEmail := x.UserEmail

		if x.UserName == "" && account.User != nil {
			signerName = account.User.Fullname
		}
		if x.UserEmail == "" && account.User != nil {
			signerEmail = account.Email
		}

		signUser := &digisign.SignerUser{
			Name:  signerName,
			Email: signerEmail,
		}

		signer := &digisign.Signer{
			SignerUser:    signUser,
			SignatureType: "ttd" + strconv.Itoa(idx+1),
			Coordinate: &digisign.Coordinate{
				LLX:  convert.IntToStr(int(math.Ceil(convert.StrToFloat64(x.Llx)))),
				LLY:  convert.IntToStr(int(math.Ceil(convert.StrToFloat64(x.Lly)))),
				URX:  convert.IntToStr(int(math.Ceil(convert.StrToFloat64(x.Urx)))),
				URY:  convert.IntToStr(int(math.Ceil(convert.StrToFloat64(x.Ury)))),
				Page: x.Page,
			},
			Visible:    "1",
			SigningSeq: 0,
		}
		signers = append(signers, signer)
	}

	if len(signers) == 0 {
		return handling.NewHttpError(nil, http.StatusBadRequest, "No signer coordinate found", handling.ERR_UNKNOWN)
	}

	filename := *doc.FileDocSigned
	if filename == "" {
		filename = convert.GenerateFileNameWithExt("pdf")
		doc.FileDocSigned = &filename
	}

	// Determine payment type
	// Doc-based: Rp 5500
	// Sign-based: Rp 3500
	// We love low cost as possible
	var paymentType digisign.PaymentType
	if len(signers) > 1 {
		paymentType = digisign.PaymentTypeDocBased
	} else {
		paymentType = digisign.PaymentTypeSignBased
	}

	doc.DocHasEmeterai = false

	// Remember? we love to low cost as possible, 😝
	// so we will use this to determine if we need to use emeterai or not for development purpose
	isEMeteraiDisabled := viper.GetBool("DISABLED_EMETERAI")
	isAlwaysOneEMeterai := viper.GetBool("ALWAYS_ONE_EMETERAI")

	emeteraiConf, ok := EMeteraiConfigMap[doc.DocumentCode]

	var emeterai *digisign.DocumentEMeterai
	if !isEMeteraiDisabled && ok && emeteraiConf.Enable {
		signersForEMeterai := signers
		if isAlwaysOneEMeterai {
			signersForEMeterai = make([]*digisign.Signer, 1)
			signersForEMeterai[0] = signers[0]
		}

		emeterai = &digisign.DocumentEMeterai{
			MeteraiPositions: digisign.GenEMeteraiCoorForSigners(
				signersForEMeterai,
				&digisign.GenEMeteraiOpts{
					Position: emeteraiConf.Position,
				},
			),

			// This document type 3 is for Surat Perjanjian only, so we will use this for now
			// TODO: Please fix if we want to use this for other document type, use dynamic value instead
			DocumentType: convert.PointerStr("3"),
		}
		doc.DocHasEmeterai = true
	}

	payload := &digisign.SendDocument{
		File: &digisign.DocumentFile{
			File:     doc.FileDoc,
			Filename: filename,
		},
		JSONField: digisign.SendDocumentJSONField{
			JSONFile: digisign.SendDocumentJSONFile{
				UserID:           "", // Leave it blank
				DocumentID:       doc.ProviderIdentifierID,
				Payment:          paymentType,
				SendTo:           signUsers,
				ReqSign:          signers,
				Redirect:         true,
				DocumentEMeterai: emeterai,

				SequenceOption: true,

				// The following are optional
				Branch: convert.PointerStr("PT PLN Pusmanpro"),
			},
		},
	}

	if err = d.sendDoc(context.Background(), account, doc, payload); err != nil {
		return err
	}

	now := time.Now()

	expiredDuration := d.client.GetExpiredDuration()
	if expiredDuration > 0 {
		docExpiredAt := now.Add(expiredDuration)
		doc.DocExpiredAt = &docExpiredAt
	} else {
		doc.DocExpiredAt = nil
	}

	doc.SentAt = &now
	doc.Status = enum.SuratDigitalSignStatusSent

	return nil
}

// SignDoc implements Provider.
func (d *digisignProvider) SignDoc(ctx context.Context, account *entity.UserDigitalSign, doc *entity.SuratDigitalSign) error {
	slog.Debug("digisignProvider.SignDoc was called")

	if account == nil || doc == nil {
		return handling.NewHttpError(nil, http.StatusBadRequest, "Account or document is empty", handling.ERR_UNKNOWN)
	}

	if !doc.IsSent() {
		return handling.NewHttpError(nil, http.StatusBadRequest, "Document not sent yet", handling.ERR_UNKNOWN)
	}

	if doc.IsSigned() {
		return handling.NewHttpError(nil, http.StatusBadRequest, "Document already signed", handling.ERR_UNKNOWN)
	}

	if doc.IsExpired() {
		return handling.NewHttpError(nil, http.StatusBadRequest, "Document is expired", handling.ERR_UNKNOWN)
	}

	if doc.ProviderIdentifierID == "" {
		return handling.NewHttpError(nil, http.StatusBadRequest, "Document ID is empty", handling.ERR_UNKNOWN)
	}

	var err error

	if err = account.CheckAccountStatus(); err != nil {
		return handling.NewHttpError(nil, http.StatusBadRequest, err.Error(), handling.ERR_UNKNOWN)
	}

	payload := &digisign.SignDocument{
		JSONField: digisign.SignDocumentJSONField{
			JSONFile: digisign.SignDocumentJSONFile{
				UserID:     "", // Leave it blank
				DocumentID: doc.ProviderIdentifierID,
				EmailUser:  account.Email,
				ViewOnly:   false,
			},
		},
	}

	logEntry := integration_log.Entry{
		ActionType: "digisign.sign_doc",
		UserID:     account.UserID,
		Timestamp:  time.Now(),
		Provider:   d.GetProviderCode(),
		Request:    payload.JSONField,
		Response:   nil,
	}
	defer func() {
		d.logger.Log(ctx, logEntry)
	}()

	if viper.GetBool("DISABLED_DIGITAL_SIGN") {
		now := time.Now()
		doc.Status = enum.SuratDigitalSignStatusSigned
		doc.SignedAt = &now
		doc.ProviderMemo = nil
		return nil
	}

	err = d.client.SignDocument(ctx, payload)
	if err != nil {
		res, err := transError(err, d.GetProviderCode())
		if err != nil {
			logEntry.Response = map[string]any{
				"error":   "sign document to digisign failed",
				"message": err.Error(),
			}
			return err
		}

		logEntry.Response = map[string]any{
			"error":   res.Code,
			"message": res.Desc,
		}

		switch res.Code {
		case "05":
			if strings.Contains(res.Desc, "user telah menandatangani") {
				now := time.Now()
				doc.Status = enum.SuratDigitalSignStatusSigned
				doc.SignedAt = &now
				doc.ProviderMemo = nil
				return nil
			}
		}

		return handling.NewHttpError(nil, http.StatusBadRequest, res.Desc, handling.ERR_UNKNOWN)
	}

	doc.Status = enum.SuratDigitalSignStatusProcessing

	if payload.Response.Link != "" {
		doc.ProviderMemo = map[string]any{
			"link": payload.Response.Link,
		}
	}

	logEntry.Response = payload.Response

	return nil
}

// DownloadDoc implements Provider.
func (d *digisignProvider) DownloadDoc(ctx context.Context, account *entity.UserDigitalSign, doc *entity.SuratDigitalSign) error {
	slog.Debug("digisignProvider.DownloadDoc was called")

	if account == nil || doc == nil {
		return handling.NewHttpError(nil, http.StatusBadRequest, "Account or document is empty", handling.ERR_UNKNOWN)
	}

	if !doc.IsSigned() {
		return handling.NewHttpError(nil, http.StatusBadRequest, "Document not signed yet", handling.ERR_UNKNOWN)
	}

	if doc.ProviderIdentifierID == "" {
		return handling.NewHttpError(nil, http.StatusBadRequest, "Document ID is empty", handling.ERR_UNKNOWN)
	}

	payload := &digisign.DownloadFileB64{
		DownloadFile: &digisign.DownloadFile{
			JSONField: digisign.DownloadFileJSONField{
				JSONFile: digisign.DownloadFileJSONFile{
					UserID:     "", // Leave it blank
					DocumentID: doc.ProviderIdentifierID,
				},
			},
		},
	}

	logEntry := integration_log.Entry{
		ActionType: "digisign.download_doc",
		UserID:     account.UserID,
		Timestamp:  time.Now(),
		Provider:   d.GetProviderCode(),
		Request:    payload.JSONField,
		Response:   nil,
	}
	defer func() {
		d.logger.Log(ctx, logEntry)
	}()

	if viper.GetBool("DISABLED_DIGITAL_SIGN") {
		doc.FileDoc = nil
		return nil
	}

	err := d.client.DownloadFileBase64(ctx, payload)
	if err != nil {
		res, err := transError(err, d.GetProviderCode())
		if err != nil {
			logEntry.Response = map[string]any{
				"error":   "download document from digisign failed",
				"message": err.Error(),
			}
			return err
		}

		logEntry.Response = map[string]any{
			"error":   res.Code,
			"message": res.Desc,
		}
		return handling.NewHttpError(nil, http.StatusBadRequest, res.Desc, handling.ERR_UNKNOWN)
	}

	doc.FileDoc = []byte(payload.Response.File)
	logEntry.Response = payload.Response

	return nil
}

// DeleteDoc implements Provider.
func (d *digisignProvider) DeleteDoc(ctx context.Context, account *entity.UserDigitalSign, doc *entity.SuratDigitalSign) error {
	slog.Debug("digisignProvider.DeleteDoc was called")

	if doc == nil {
		return handling.NewHttpError(nil, http.StatusBadRequest, "Document is empty", handling.ERR_UNKNOWN)
	}

	now := time.Now()
	doc.ExpiredAt = &now
	doc.ExpiredReason = convert.PointerStr("Document is rejected or deleted")
	doc.Status = enum.SuratDigitalSignStatusExpired
	return nil
}
