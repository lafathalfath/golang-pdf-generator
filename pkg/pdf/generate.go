package pdf

import (
	"bytes"
	"context"
	"embed"
	"html/template"
	"net/url"
	"os"
	"sync"
	"time"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

//go:embed templates/*
var templateFS embed.FS

var (
	browserAllocOnce   sync.Once
	browserAllocCtx    context.Context
	browserAllocCancel context.CancelFunc
)

func getBrowserAllocator() context.Context {
	browserAllocOnce.Do(func() {
		allocOpts := append(chromedp.DefaultExecAllocatorOptions[:],
			chromedp.Flag("no-sandbox", true),
			chromedp.Flag("disable-gpu", true),
			chromedp.Flag("disable-dev-shm-usage", true),
		)
		if p := os.Getenv("CHROME_PATH"); p != "" {
			allocOpts = append(allocOpts, chromedp.ExecPath(p))
		}

		browserAllocCtx, browserAllocCancel = chromedp.NewExecAllocator(context.Background(), allocOpts...)
	})
	return browserAllocCtx
}

// CloseAllocator releases the shared Chrome allocator. It is intended for
// application shutdown hooks and tests that need to clean up browser state.
func CloseAllocator() {
	if browserAllocCancel != nil {
		browserAllocCancel()
	}
}

// example:
//
//	Options{
//		Width:        8.27,
//		Height:       12.99,
//		MarginTop:    0.2,
//		MarginBottom: 0.2,
//		MarginLeft:   0.2,
//		MarginRight:  0.2,
//		ShowFooter:   true,
//		FooterHTML: `
//			<div style="
//				width:100%;
//				font-size:10px;
//				text-align:center;
//			">
//				Page
//				<span class="pageNumber"></span>
//				/
//				<span class="totalPages"></span>
//			</div>
//		`,
//	}
type Options struct {
	Width  float64
	Height float64

	MarginTop    float64
	MarginBottom float64
	MarginLeft   float64
	MarginRight  float64

	ShowFooter bool
	FooterHTML string
}

func defaultOptions() Options {
	return Options{
		Width:        8.27,
		Height:       11.69,
		MarginTop:    0.2,
		MarginBottom: 0.2,
		MarginLeft:   0.2,
		MarginRight:  0.2,
		ShowFooter:   false,
	}
}

// RenderHTML renders a Go HTML template from content string with the given data.
// name is used only for error messages.
func RenderHTML(name, tmplContent string, data any) (string, error) {
	tmpl, err := template.New(name).Parse(tmplContent)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err = tmpl.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// generate pdf from html string.
// ctx is used as the parent for the browser context; a 30-second timeout is
// applied on top so a hung Chromium cannot block indefinitely.
func Generate(ctx context.Context, htmlStr string, opts *Options) (pdfBuf []byte, err error) {

	if opts == nil {
		def := defaultOptions()
		opts = &def
	}

	tmp, err := os.CreateTemp("", "scm-pdf-*.html")
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmp.Name())
	defer tmp.Close()

	if _, err = tmp.WriteString(htmlStr); err != nil {
		return nil, err
	}
	if err = tmp.Close(); err != nil {
		return nil, err
	}

	browserCtx, browserCancel := chromedp.NewContext(getBrowserAllocator())
	defer browserCancel()

	tCtx, tCancel := context.WithTimeout(browserCtx, 30*time.Second)
	defer tCancel()

	fileURL := (&url.URL{Scheme: "file", Path: tmp.Name()}).String()
	err = chromedp.Run(tCtx,
		chromedp.Navigate(fileURL),

		chromedp.WaitReady("body"),

		chromedp.ActionFunc(func(ctx context.Context) error {
			pdf := page.PrintToPDF().
				WithPaperWidth(opts.Width).
				WithPaperHeight(opts.Height).
				WithMarginTop(opts.MarginTop).
				WithMarginBottom(opts.MarginBottom).
				WithMarginLeft(opts.MarginLeft).
				WithMarginRight(opts.MarginRight).
				WithPrintBackground(true)

			if opts.ShowFooter {
				pdf = pdf.
					WithDisplayHeaderFooter(true).
					WithHeaderTemplate(`<div></div>`).
					WithFooterTemplate(opts.FooterHTML)
			}
			pdfBuf, _, err = pdf.Do(ctx)
			return err
		}),
	)

	if err != nil {
		return
	}

	return
}

// GenerateFromTemplate renders templateFileName from the embedded templates
// directory and converts it to a PDF. templateFileName must be the file name
// only (e.g. "something_template.html"). opts may be nil to use defaults.
func GenerateFromTemplate(
	ctx context.Context,
	templateFileName string,
	data any,
	opts *Options,
) ([]byte, error) {
	src, err := templateFS.ReadFile("templates/" + templateFileName)
	if err != nil {
		return nil, err
	}
	html, err := RenderHTML(templateFileName, string(src), data)
	if err != nil {
		return nil, err
	}
	return Generate(ctx, html, opts)
}

// GenerateMultipleFromTemplate renders templateFileName from the embedded templates
// directory and converts it to a PDF. templateFileName must be the file name
// only (e.g. "something_template.html"). opts may be nil to use defaults.
func GenerateMultipleFromTemplate(
	ctx context.Context,
	templateFileName string,
	datas []any,
	opts *Options,
) ([][]byte, error) {
	src, err := templateFS.ReadFile("templates/"+templateFileName)
	if err != nil {
		return nil, err
	}
	var pdfBuffs [][]byte
	for _, data := range datas {
		html, err := RenderHTML(templateFileName, string(src), data)
		if err != nil {
			return nil, err
		}
		pdfBuf, err := Generate(ctx, html, opts)
		if err != nil {
			return nil, err
		}
		pdfBuffs = append(pdfBuffs, pdfBuf)
	}
	return pdfBuffs, nil
}
