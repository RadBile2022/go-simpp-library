package pdfgen

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/dev-digitalproject/go-simpp-library/pkg/utils"
	"github.com/dev-digitalproject/go-simpp-library/value_object/v1/utils/convert"
	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
	rodutils "github.com/go-rod/rod/lib/utils"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/ysmood/gson"
)

type paperSize struct {
	height *float64
	width  *float64
}

// https://www.a4-size.com
var paperSizes = map[string]paperSize{
	"A4": {
		height: gson.Num(11.693),
		width:  gson.Num(8.268),
	},
}

type PDFPage struct {
	Err          error
	page         *rod.Page
	paperSize    string
	lanscape     bool
	headerFooter bool
	compression  bool
}

func newPDFPage(page *rod.Page, err error) *PDFPage {
	return &PDFPage{
		Err:          err,
		page:         page,
		paperSize:    "A4",
		lanscape:     false,
		headerFooter: false,
	}
}

func (p *PDFPage) Compression() *PDFPage {
	p.compression = true
	return p
}

func (p *PDFPage) HeaderFooter() *PDFPage {
	p.headerFooter = true
	return p
}

func (p *PDFPage) Landscape() *PDFPage {
	p.lanscape = true
	return p
}

func (p *PDFPage) Potrait() *PDFPage {
	p.lanscape = false
	return p
}

func (p *PDFPage) HTML() (string, error) {
	if p.Err != nil {
		return "", p.Err
	}

	return p.page.MustHTML(), nil
}

func (p *PDFPage) Stream() (io.ReadCloser, error) {
	if p.Err != nil {
		return nil, p.Err
	}

	size := paperSizes[p.paperSize]

	if p.lanscape {
		size = paperSize{
			height: size.width,
			width:  size.height,
		}
	}

	nowStr := utils.WIBDateFormat(time.Now().UTC(), "02 January 2006 15:04:05") + " WIB"

	footerTemplate := `
		<div style="width: 100%;font-size:8px;margin-top:5mm;margin-left:10mm;margin-right:10mm;display:flex;justify-content:space-between;align-items:center;">
      <p style="color:black;opacity:0.7;">Dokumen ini dibuat otomatis melalui aplikasi SIMPP Ultimate pada {{date}}.</p>
      <div>
        <span class="pageNumber"></span> / <span class="totalPages"></span>
      </div>
    </div>`
	footerTemplate = strings.Replace(footerTemplate, "{{date}}", nowStr, 1)

	pdfOptions := &proto.PagePrintToPDF{
		PaperHeight:         size.height,
		PaperWidth:          size.width,
		MarginTop:           gson.Num(0.0),
		MarginBottom:        gson.Num(0.0),
		MarginLeft:          gson.Num(0.0),
		MarginRight:         gson.Num(0.0),
		Scale:               gson.Num(1.0),
		DisplayHeaderFooter: p.headerFooter,
		HeaderTemplate:      `<span></span>`,
		FooterTemplate:      footerTemplate,
		PreferCSSPageSize:   true,
		Landscape:           p.lanscape,
		TransferMode:        proto.PagePrintToPDFTransferModeReturnAsStream,
	}

	pdf, err := p.page.PDF(pdfOptions)
	if err != nil {
		p.Err = err
		return nil, p.Err
	}

	if p.compression {
		return p.optimizeViaFile(pdf)
	}

	return pdf, nil
}

func (p *PDFPage) optimizeViaFile(rc io.ReadCloser) (io.ReadCloser, error) {
	defer rc.Close()

	tempDir, err := os.MkdirTemp("", "pdf_opt")
	if err != nil {
		return nil, err
	}

	filename := convert.GenerateFileNameWithExt("pdf")
	inputPath := filepath.Join(tempDir, filename)
	outputPath := filepath.Join(tempDir, filename)

	inputFile, err := os.Create(inputPath)
	if err != nil {
		return nil, err
	}

	_, err = io.Copy(inputFile, rc)
	inputFile.Close()
	if err != nil {
		os.RemoveAll(tempDir)
		return nil, err
	}

	conf := model.NewDefaultConfiguration()
	conf.Optimize = true
	conf.OptimizeDuplicateContentStreams = true
	conf.OptimizeResourceDicts = true

	err = api.OptimizeFile(inputPath, outputPath, conf)
	if err != nil {
		os.RemoveAll(tempDir)
		return nil, err
	}

	return &FileReadCloser{
		path:    outputPath,
		tempDir: tempDir,
	}, nil
}

func (p *PDFPage) SaveFile(path string) error {
	if p.Err != nil {
		return p.Err
	}

	pdf, err := p.Stream()
	if err != nil {
		return err
	}

	return rodutils.OutputFile(path, pdf)
}

func (p *PDFPage) SaveHtml(path string) error {
	if p.Err != nil {
		return p.Err
	}
	html, err := p.HTML()
	if err != nil {
		p.Err = err
		return err
	}
	return rodutils.OutputFile(path, []byte(html))
}
