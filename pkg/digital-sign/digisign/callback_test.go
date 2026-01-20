package digisign

import (
	"context"
	"net/url"
	"testing"
)

var (
	testAesKey              = "RBazsYSDTuShYbUG" // this is a fake AES key
	activationMsgExample, _ = url.QueryUnescape("B9zrGI4dF0PAPWDsaTBgrbxWNX%2Fi6qnJhfi%2BrVl9DXuPtMkchM6WIS3b4HRIdWWiFtZAhJqdntS0%0AOAp4L8s7lcH5ER2gVls%2BdYmLnyRDIC3acfsW8ka2MBeBcXb0JpvvC6o8Z%2Fs2%2BCkicCG%2BTPpYBdp%2B%0A6ON36F0b7CE4EfTDXsw%3D")
	expectedActivationJson  = `{"result":"00","notif":"Proses Aktivasi Berhasil","email_user":"testing@tandatanganku.com","nik":"3275094801950033"}`

	documentMsgExample, _ = url.QueryUnescape("Cij6Jz9ui76E5Ky%2FqJRqt5jMp1gx%2Bz1onr2%2FO%2Fb%2FQQOlCOI%2FsNbocobyzf4XkeXTCZRJ%2B7r7J3%2FI%0AjMKCjBpOTpZuuhUUeQTD%2BmU43vsKbSKj0oQxhKUvUG%2BNcdYcTSRiM3ikRaMiBB4rrxQXdEwUu18r%0A1naOnZwvJw0ZnEx94Z4%3D")
	expectedDocumentJson  = `{"document_id":"IdDoc_002","status_document":"complete","result":"00","email_user":"testing5@digisign.id","notif":"Sukses"}`
)

func TestDigisignMessageDecrypter(t *testing.T) {
	decryptedMessage, err := CallbackMessageDecrypter(activationMsgExample, testAesKey)
	if err != nil {
		t.Errorf("expected nil error, got %v", err)
		return
	}

	if decryptedMessage != expectedActivationJson {
		t.Errorf("expected %v, got %v", expectedActivationJson, decryptedMessage)
	}
}

func TestDigisignActivationCallbackHandler(t *testing.T) {
	client := &DigisignClient{
		aesKey: testAesKey,
	}

	onActivationCallback := func(ctx context.Context, activation ActivationCallback) error {
		if activation.Result != "00" {
			t.Errorf("expected 00, got %v", activation.Result)
		}

		if activation.Notif != "Proses Aktivasi Berhasil" {
			t.Errorf("expected Proses Aktivasi Berhasil, got %v", activation.Notif)
		}

		return nil
	}

	opts := &DigisignOptions{
		OnActivationCallback: onActivationCallback,
	}

	err := activationCallbackHandler(context.Background(), activationMsgExample, client, opts)
	if err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
}

func TestDigisignDocumentCallbackHandler(t *testing.T) {
	client := &DigisignClient{
		aesKey: testAesKey,
	}

	onDocumentCallback := func(ctx context.Context, document DocumentCallback) error {
		if document.Result != "00" {
			t.Errorf("expected 00, got %v", document.Result)
		}

		if document.Notif != "Sukses" {
			t.Errorf("expected Sukses, got %v", document.Notif)
		}

		return nil
	}

	opts := &DigisignOptions{
		OnDoucmentCallback: onDocumentCallback,
	}

	err := documentCallbackHandler(context.Background(), documentMsgExample, client, opts)
	if err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
}
