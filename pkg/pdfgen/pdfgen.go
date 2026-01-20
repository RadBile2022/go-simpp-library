package pdfgen

import (
	"bytes"
	"errors"
	"html/template"
	"log"
	"log/slog"
	"mime"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/spf13/viper"
)

const localhost = "http://localhost"

type PDFGen interface {
	Close()
	FromTemplate(html string, data any) *PDFPage
}

func New() PDFGen {
	wsURL := viper.GetString("ROD_BROWSER_URL")
	if wsURL == "" {
		slog.Error("ROD_BROWSER_URL is required")
		return nil
	}

	pagePoolCount := viper.GetInt("ROD_BROWSER_PAGE_POOL")
	if pagePoolCount == 0 {
		pagePoolCount = 3
	}

	l, err := launcher.NewManaged(wsURL)
	if err != nil {
		log.Fatalf("ROD cannot connect to websocket: %s", wsURL)
	}

	l.Set("disable-gpu").Delete("disable-gpu")

	browser := rod.New().Client(l.MustClient()).MustConnect()

	log.Println("Connection to Rod Browser established successfully...")

	return &pdfgen{
		browser:  browser,
		pagePool: rod.NewPagePool(pagePoolCount),
	}
}

type pdfgen struct {
	browser  *rod.Browser
	pagePool rod.Pool[rod.Page]
}

func (g *pdfgen) generatePageFromTemplate(html string, data any) (*rod.Page, error) {
	if html == "" {
		return nil, errors.New("failed to generate PDF")
	}

	if data == nil {
		return nil, errors.New("failed to generate PDF")
	}

	funcMap := template.FuncMap{
		"safeHTML": func(s string) template.HTML {
			return template.HTML(s)
		},
		"html": func(s string) template.HTML {
			return template.HTML(s)
		},
	}

	t := template.Must(template.New("template").Funcs(funcMap).Parse(html))
	var buf bytes.Buffer
	err := t.Execute(&buf, data)
	if err != nil {
		return nil, err
	}

	page := g.newPage()
	defer g.pagePool.Put(page)

	router := page.HijackRequests()
	defer router.MustStop()

	router.MustAdd("*", func(h *rod.Hijack) {
		h.Response.SetHeader("Content-Type", mime.TypeByExtension(".html"))
		h.Response.SetBody(buf.Bytes())
	})

	go router.Run()

	page = page.MustNavigate(localhost).MustWaitLoad()

	return page, nil
}

func (g *pdfgen) newPage() *rod.Page {
	p := g.pagePool.MustGet(func() *rod.Page {
		return g.browser.MustIncognito().MustPage()
	})
	return p
}

func (g *pdfgen) FromTemplate(html string, data any) *PDFPage {
	pdfPage := newPDFPage(g.generatePageFromTemplate(html, data))
	return pdfPage
}

func (g *pdfgen) Close() {
	slog.Info("Closing PDFGen...")
	g.pagePool.Cleanup(cleanup)
	g.browser.MustClose()
}

var cleanup = func(p *rod.Page) {
	p.MustClose()
}
