package digisign

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"regexp"
	"runtime/debug"
)

type CallbackEventType string

const (
	ActivationEvent CallbackEventType = "activation"
	DocumentEvent   CallbackEventType = "document"
)

type CallbackHandlerFunc func(ctx context.Context, data *CallbackData) error

type CallbackData struct {
	Event   CallbackEventType
	Message string

	RequestPath      string
	RequestId        string
	RequestUserAgent string
	RequestIp        string
}

type ActivationCallback struct {
	// Response code of the activation process
	Result string `json:"result"`

	// Response message of the activation process
	Notif string `json:"notif"`

	// Email of the user associated with this activation
	EmailUser string `json:"email_user"`

	// National ID number of the user
	Nik string `json:"nik"`
}

type DocumentIDPart struct {
	ServiceCode string `json:"service_code"`
	Version     string `json:"version"`
	Date        string `json:"date"`
	Random      string `json:"random"`
	DocCode     string `json:"doc_code"`
}

type DocumentID string

func (d DocumentID) String() string {
	return string(d)
}

func (d DocumentID) Parse() *DocumentIDPart {
	// use regex to parse the document ID
	re := regexp.MustCompile(DocumentIDRegex)
	matches := re.FindStringSubmatch(string(d))

	if len(matches) < 6 {
		// try to parse legacy format
		return d.ParseLegacy()
	}

	return &DocumentIDPart{
		ServiceCode: matches[1],
		Version:     matches[2],
		Date:        matches[3],
		Random:      matches[4],
		DocCode:     matches[5],
	}
}

func (d DocumentID) ParseLegacy() *DocumentIDPart {
	DocumentIDRegex := `(.*)\SDS(v[\d]+)\S([\d]{8})\S([A-Za-z0-9]{5})$`
	re := regexp.MustCompile(DocumentIDRegex)
	matches := re.FindStringSubmatch(string(d))

	if len(matches) < 5 {
		return nil
	}

	return &DocumentIDPart{
		ServiceCode: "00",
		Version:     matches[2],
		Date:        matches[3],
		Random:      matches[4],
		DocCode:     matches[1],
	}
}

type DocumentCallback struct {
	// Unique identifier of the document that has been signed
	DocumentID DocumentID `json:"document_id"`

	/**
	 * Current status of the document
	 * The value is one of the following:
	 * complete = all of signers have signed the document
	 * waiting = there is a user who has not signed the document
	 */
	StatusDocument string `json:"status_document"`

	// Response code of the document processing
	Result string `json:"result"`

	// Response message of the document processing
	Notif string `json:"notif"`

	// Email of the user associated with this document
	EmailUser string `json:"email_user"`
}

type (
	OnDigisignActivationCallback func(ctx context.Context, activation ActivationCallback) error
	OnDigisignDocumentCallback   func(ctx context.Context, document DocumentCallback) error
)

func documentCallbackHandler(ctx context.Context, msg string, client *DigisignClient, opts *DigisignOptions) error {
	slog.Debug("DigisignDocumentCallbackHandler was called")

	if msg == "" {
		return errors.New("message is required")
	}

	decryptedMessage, err := CallbackMessageDecrypter(msg, client.aesKey)
	if err != nil {
		return errors.New("failed to decrypt message")
	}

	var data DocumentCallback
	err = json.Unmarshal([]byte(decryptedMessage), &data)
	if err != nil {
		return errors.New("invalid message format")
	}

	defer func() {
		if r := recover(); r != nil {
			slog.Error("recovered from panic", slog.Any("error", r))
			debug.PrintStack()
		}
	}()

	if opts.OnDoucmentCallback != nil {
		return opts.OnDoucmentCallback(ctx, data)
	}

	return nil
}

func activationCallbackHandler(ctx context.Context, msg string, client *DigisignClient, opts *DigisignOptions) error {
	slog.Debug("DigisignActivationCallbackHandler was called")

	if msg == "" {
		return errors.New("message is required")
	}
	decryptedMessage, err := CallbackMessageDecrypter(msg, client.aesKey)
	if err != nil {
		return errors.New("failed to decrypt message")
	}
	var data ActivationCallback
	err = json.Unmarshal([]byte(decryptedMessage), &data)
	if err != nil {
		return errors.New("invalid message format")
	}

	defer func() {
		if r := recover(); r != nil {
			slog.Error("recovered from panic", slog.Any("error", r))
		}
	}()

	if opts.OnActivationCallback != nil {
		return opts.OnActivationCallback(ctx, data)
	}
	return nil
}

func createCallbackHandler(
	client *DigisignClient,
	opts *DigisignOptions,
) (onActivationHandler CallbackHandlerFunc, onDocumentHandler CallbackHandlerFunc) {
	getRequestInfo := func(data *CallbackData) map[string]string {
		info := map[string]string{
			"user_agent": data.RequestUserAgent,
			"remote_ip":  data.RequestIp,
			"endpoint":   data.RequestPath,
		}
		return info
	}

	addRequestInfoToContext := func(ctx context.Context, data *CallbackData) context.Context {
		info := getRequestInfo(data)
		return context.WithValue(ctx, "request_info", info)
	}

	onActivationHandler = func(ctx context.Context, data *CallbackData) error {
		ctx = addRequestInfoToContext(ctx, data)

		err := activationCallbackHandler(ctx, data.Message, client, opts)
		if err != nil {
			return err
		}
		return nil
	}
	onDocumentHandler = func(ctx context.Context, data *CallbackData) error {
		ctx = addRequestInfoToContext(ctx, data)

		err := documentCallbackHandler(ctx, data.Message, client, opts)
		if err != nil {
			return err
		}
		return nil
	}
	return
}
