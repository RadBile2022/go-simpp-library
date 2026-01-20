package digisign

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
)

type DigisignOptions struct {
	// DocIDPrefix is the prefix of the document ID that will be used for generating document IDs.
	// optional, if not provided, the default prefix will be used.
	DocIDPrefix string

	// PartnerID is the email address that registered in digisign as a partner.
	PartnerID string

	// IsSanbox is a flag to determine whether the client is in sandbox mode or not.
	IsSanbox bool

	// ApiUrl is the base url of digisign api.
	ApiUrl string

	// SecretToken is the secret token that registered in digisign.
	SecretToken string

	// AesKey is the aes key that used to encrypt and decrypt the message.
	AesKey string

	// OnActivationCallback is a callback function that will be called when an activation callback from digisign is received.
	OnActivationCallback func(ctx context.Context, activation ActivationCallback) error

	// OnDoucmentCallback is a callback function that will be called when a document callback from digisign is received.
	OnDoucmentCallback func(ctx context.Context, document DocumentCallback) error
}

// request in api request
// response in api callback

func New(opts *DigisignOptions) (*DigisignClient, error) {
	if opts == nil {
		return nil, errors.New("no option provided")
	}

	return privateNew(opts)
}

func privateNew(opts *DigisignOptions) (*DigisignClient, error) {
	if opts.PartnerID == "" {
		return nil, errors.New("Digisign.PartnerID is required")
	}

	if opts.ApiUrl == "" {
		return nil, errors.New("Digisign.ApiUrl is required")
	}

	if opts.SecretToken == "" {
		return nil, errors.New("Digisign.SecretToken is required")
	}

	if opts.AesKey == "" {
		return nil, errors.New("Digisign.AesKey is required")
	}

	docIDPrefix := CleanDocPrefix(opts.DocIDPrefix)
	if docIDPrefix == "" {
		docIDPrefix = "00"
	}

	cl := &DigisignClient{
		DocIDPrefix: docIDPrefix,

		Code: "digisign",

		docExpiredDuration: 0, // no expiration by default
		partnerId:          opts.PartnerID,
		apiUrl:             opts.ApiUrl,
		secretToken:        opts.SecretToken,
		aesKey:             opts.AesKey,
		isSanbox:           opts.IsSanbox,

		httpClient: &http.Client{
			Timeout: time.Second * time.Duration(200),
		},

		opts: opts,
	}

	if opts.OnActivationCallback == nil {
		opts.OnActivationCallback = func(ctx context.Context, activation ActivationCallback) error {
			return errors.New("no activation callback provided")
		}
	}

	if opts.OnDoucmentCallback == nil {
		opts.OnDoucmentCallback = func(ctx context.Context, document DocumentCallback) error {
			return errors.New("no document callback provided")
		}
	}

	onActivationCallbackHandler, onDocumentCallbackHandler := createCallbackHandler(
		cl,
		opts,
	)

	cl.ActivationCallbackHandler = onActivationCallbackHandler
	cl.DocumentCallbackHandler = onDocumentCallbackHandler

	return cl, nil
}

type DigisignClient struct {
	Code string

	DocIDPrefix string

	docExpiredDuration time.Duration

	partnerId   string
	apiUrl      string
	secretToken string
	aesKey      string
	isSanbox    bool

	opts       *DigisignOptions
	httpClient *http.Client

	ActivationCallbackHandler CallbackHandlerFunc
	DocumentCallbackHandler   CallbackHandlerFunc
}

func (d *DigisignClient) SetOnDocumentCallback(callback func(ctx context.Context, document DocumentCallback) error) {
	d.opts.OnDoucmentCallback = callback
}

func (d *DigisignClient) SetOnActivationCallback(callback func(ctx context.Context, activation ActivationCallback) error) {
	d.opts.OnActivationCallback = callback
}

func (d *DigisignClient) GetExpiredDuration() time.Duration {
	if d.docExpiredDuration <= 0 {
		return 0 // no expiration
	}
	return d.docExpiredDuration
}

func (d *DigisignClient) GenerateDocID(docType string) string {
	// {DOC_PREFIX}_v1_{date:yyyymmdd}_{random_alpha:4}_{doc_type}
	// examples:
	// - 02_v1_20231001_abcd_SP

	if docType == "" {
		docType = "00" // default document type
	}

	parts := []string{
		d.DocIDPrefix,
		"v1",
		time.Now().Format("20060102"),
		GenerateRandomString(4),
		docType,
	}

	return strings.Join(parts, "_")
}
