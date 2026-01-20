package digitalsign

import (
	"context"
	"strings"

	"github.com/dev-digitalproject/go-simpp-library/entity"
	"github.com/dev-digitalproject/go-simpp-library/enum"
	"github.com/dev-digitalproject/go-simpp-library/pkg/webhook"
)

type Document struct {
	// DocumentID is the identifier of the document,
	// It should be unique for each document.
	// It can be empty if the provider generates the document ID itself.
	ID string

	// Doc is the document content in bytes.
	Doc []byte

	// Coors is the list of signers and their signature or e-meterai coordinates.
	Coors []entity.SuratSignerCoordinate
}

type Provider interface {
	GetProviderClient() any
	GetProviderCode() string

	HasCallback() bool
	HasDeleteDoc() bool
	HasSendOTP() bool

	SetupCallbackEvent(documentCode enum.DocumentTypeCode, h1 ProviderDocumentCallbackHandler, h2 ProviderActivationCallbackHandler)
	SetupWebhook(ctx context.Context, webhookGateway webhook.WebhookGateway)

	SendDoc(ctx context.Context, account *entity.UserDigitalSign, doc *entity.SuratDigitalSign) error
	SignDoc(ctx context.Context, account *entity.UserDigitalSign, doc *entity.SuratDigitalSign) error
	DownloadDoc(ctx context.Context, account *entity.UserDigitalSign, doc *entity.SuratDigitalSign) error
	DeleteDoc(ctx context.Context, account *entity.UserDigitalSign, doc *entity.SuratDigitalSign) error
}

type ProviderDocumentCallbackHandler interface {
	OnDocumentCallback(ctx context.Context, account *entity.UserDigitalSign, doc *entity.SuratDigitalSign) error
}

type ProviderActivationCallbackHandler interface {
	OnActivationCallback(ctx context.Context, account *entity.UserDigitalSign, doc *entity.SuratDigitalSign) error
}

func NewDigitalSign() *DigitalSignature {
	return &DigitalSignature{
		providersCount: 0,
		providers:      make(map[string]Provider),
		activeProvider: nil,
	}
}

type DigitalSignature struct {
	providersCount int
	providers      map[string]Provider
	activeProvider Provider
}

func (d *DigitalSignature) RegisterProvider(provider Provider) *DigitalSignature {
	if provider == nil {
		return d
	}

	if d.providers == nil {
		d.providers = make(map[string]Provider)
	}

	code := provider.GetProviderCode()
	_, ok := d.providers[code]
	if ok {
		return d
	}

	d.providers[code] = provider
	d.providersCount++

	return d
}

func (d *DigitalSignature) SetActiveProvider(providerCode string) *DigitalSignature {
	provider, ok := d.providers[providerCode]
	if !ok {
		return d
	}
	d.activeProvider = provider
	return d
}

func (d *DigitalSignature) GetActiveProvider() Provider {
	return d.activeProvider
}

type providerError struct {
	Code string
	Desc string
}

func transError(err error, code string) (*providerError, error) {
	if !strings.HasPrefix(err.Error(), code) {
		return nil, err
	}
	parts := strings.SplitN(err.Error(), ":", 3)
	if len(parts) != 3 {
		return nil, err
	}
	return &providerError{
		Code: parts[1],
		Desc: parts[2],
	}, nil
}
