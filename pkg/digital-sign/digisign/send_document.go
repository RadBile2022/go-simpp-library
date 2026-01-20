package digisign

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"strings"
)

type PaymentType string

const (
	// Sign based
	PaymentTypeSignBased PaymentType = "2"

	// Document based
	PaymentTypeDocBased PaymentType = "3"
)

type Coordinate struct {
	// Lower left x coordinate
	LLX string `json:"llx"`

	// Lower left y coordinate
	LLY string `json:"lly"`

	// Upper right x coordinate
	URX string `json:"urx"`

	// Upper right y coordinate
	URY string `json:"ury"`

	// Page number
	Page string `json:"page"`
}

type SignerUser struct {
	// User name
	Name string `json:"name"`

	// User email
	Email string `json:"email"`
}

type Signer struct {
	*SignerUser

	/**
	* Signature type.
	* The value is one of the following:
	* ttd = Tanda Tangan Digital
	* prf = Paraf
	* Default is ttd
	 */
	SignatureType string `json:"user"`

	// Coordinate of signature position
	*Coordinate

	/**
	* Use to indicate the document is visible or not.
	* The value is one of the following:
	* 0 = Not visible
	* 1 = Visible
	* Default is 1
	 */
	Visible string `json:"visible"`

	// Sequence of signing process. 1-index based. Default is 0
	SigningSeq int `json:"signing_seq"`
}

type DocumentEMeterai struct {
	// Mandatory if you want to add meterai feature
	MeteraiPositions []*Coordinate `json:"meterai-positions,omitempty"`

	/**
	 * The type of document.
	 * This type is mandatory if you want to add meterai feature.
	 * The value is one of the following:
	 * 2 = Dokumen Transaksi, Surat Berharga, Akta Pejabat, Akta Notaris, Dokumen lain-lain, Dokumen Lelang
	 * 3 = Surat Keterangan, Surat Perjanjian, Surat Lainnya
	 * 4a = Dokumen pernyataan jumlah uang lebih dari Sjt, Dokumen penerimaan uang (lebih dari 5 juta)
	 * 4b = Dokumen pelunasan utang (lebih dari 5 juta)
	 */
	DocumentType *string `json:"document_type,omitempty"`
}

type SendDocumentJSONFile struct {
	// Email of Admin partner (registered on Digisign)
	// Please leave it empty since it will be replaced by the system
	UserID string `json:"userid"`

	// Partner DocumentID, must be unique
	DocumentID string `json:"document_id"`

	/**
	* Digital signature payment type.
	* The value is one of the following:
	* 0 = Auto, system will determine the lowest cost between sign based and document based.
	* 2 = Sign based
	* 3 = Document based
	* Default is 3 (Document Based)
	 */
	Payment PaymentType `json:"payment"`

	// When set to true, the document will be redirected to the specified URL after the signing process is completed.
	Redirect bool `json:"redirect"`

	// Branch name (optional)
	Branch *string `json:"branch,omitempty"`

	/**
	* Default: true
	* true = signing process will be carried out sequentially
	* false = signing process will be carried out in no particular order
	 */
	SequenceOption bool `json:"sequence_option"`

	// List of user email can view the document
	SendTo []*SignerUser `json:"send-to"`

	// List of user email can sign the document and view the document
	ReqSign []*Signer `json:"req-sign,omitempty"`

	*DocumentEMeterai
}

type SendDocumentJSONField struct {
	JSONFile SendDocumentJSONFile `json:"JSONFile"`
}

type DocumentFile struct {
	File     []byte
	Filename string
}

func (f *DocumentFile) write(w *multipart.Writer, fieldname string) error {
	fileW, err := w.CreateFormFile(fieldname, f.Filename)
	if err != nil {
		return errors.New("failed to create form file")
	}
	if _, err = fileW.Write(f.File); err != nil {
		return errors.New("failed to write file")
	}
	return nil
}

type SendDocument struct {
	JSONField SendDocumentJSONField `json:"jsonfield"`

	// Document file in PDF format
	File *DocumentFile `json:"file"`

	Response *sendDocumentJSONFieldResponse
}

func (e *SendDocument) ToFormData(client *DigisignClient, v io.Writer) (string, error) {
	e.JSONField.JSONFile.UserID = client.partnerId

	jsonField, err := json.Marshal(e.JSONField)
	if err != nil {
		return "", err
	}

	jsonFieldStr := string(jsonField)

	// If the jsonFieldStr does not contain `send-to`, add it
	if !strings.Contains(jsonFieldStr, `send-to`) {
		var jsonFieldMap map[string]any
		if err := json.Unmarshal(jsonField, &jsonFieldMap); err != nil {
			return "", err
		}
		jsonFieldMap["send-to"] = []string{}
		jsonField, err = json.Marshal(jsonFieldMap)
		if err != nil {
			return "", err
		}
		jsonFieldStr = string(jsonField)
	}

	mw := multipart.NewWriter(v)

	err = mw.WriteField("jsonfield", jsonFieldStr)
	if err != nil {
		return "", err
	}

	if err = e.File.write(mw, "file"); err != nil {
		return "", err
	}

	if err = mw.Close(); err != nil {
		return "", errors.New("failed to close multipart writer")
	}

	return mw.FormDataContentType(), nil
}

type sendDocumentJSONFieldResponse struct {
	Result string `json:"result"`
	Notif  string `json:"notif"`
	RefTrx string `json:"refTrx"`
}

// This API used to send documents that will be signed by the user
func (d *DigisignClient) SendDocument(ctx context.Context, e *SendDocument) error {
	slog.Debug("DigisignClient.SendDocument was called")

	var result sendDocumentJSONFieldResponse
	err := d.apiRequest(ctx, "/SendDocMitraAT.html", e, &result)
	if err != nil {
		return err
	}

	if result.Result == "00" {
		e.Response = &result
		return nil
	}

	return fmt.Errorf("digisign:%s:%s", result.Result, result.Notif)
}
