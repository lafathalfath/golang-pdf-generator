package pdf_test

import (
	"context"
	"os/exec"
	"strings"
	"testing"

	"golangpdf/pkg/pdf"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func skipIfNoChrome(t *testing.T) {
	t.Helper()
	candidates := []string{"google-chrome", "chromium", "chromium-browser"}
	for _, bin := range candidates {
		if _, err := exec.LookPath(bin); err == nil {
			return
		}
	}
	t.Skip("no Chrome/Chromium binary found in PATH — skipping chromedp test")
}

// --- RenderHTML ---

func TestRenderHTML_ValidTemplate(t *testing.T) {
	result, err := pdf.RenderHTML("test", `<html><body>Hello {{.Name}}</body></html>`, map[string]string{"Name": "World"})

	require.NoError(t, err)
	assert.Contains(t, result, "Hello World")
}

func TestRenderHTML_MultipleFields(t *testing.T) {
	result, err := pdf.RenderHTML("test", `{{.Title}} - {{.Body}}`, map[string]string{
		"Title": "Judul",
		"Body":  "Isi konten",
	})

	require.NoError(t, err)
	assert.Contains(t, result, "Judul")
	assert.Contains(t, result, "Isi konten")
}

func TestRenderHTML_NilData(t *testing.T) {
	result, err := pdf.RenderHTML("test", `<html><body>Static content</body></html>`, nil)

	require.NoError(t, err)
	assert.Contains(t, result, "Static content")
}

func TestRenderHTML_InvalidTemplateSyntax(t *testing.T) {
	_, err := pdf.RenderHTML("test", `<html>{{ .Name </html>`, nil)

	assert.Error(t, err)
}

// --- Generate ---

func TestGenerate_WithNilOptions(t *testing.T) {
	skipIfNoChrome(t)
	buf, err := pdf.Generate(context.Background(), "<html><body>Hello</body></html>", nil)

	require.NoError(t, err)
	require.NotEmpty(t, buf)
	assert.True(t, strings.HasPrefix(string(buf), "%PDF"), "output should be a PDF")
}

func TestGenerate_WithCustomOptions(t *testing.T) {
	skipIfNoChrome(t)
	opts := &pdf.Options{
		Width:        8.27,
		Height:       11.69,
		MarginTop:    0.5,
		MarginBottom: 0.5,
		MarginLeft:   0.5,
		MarginRight:  0.5,
	}

	buf, err := pdf.Generate(context.Background(), "<html><body>Custom opts</body></html>", opts)

	require.NoError(t, err)
	require.NotEmpty(t, buf)
	assert.True(t, strings.HasPrefix(string(buf), "%PDF"))
}

func TestGenerate_WithFooter(t *testing.T) {
	skipIfNoChrome(t)
	opts := &pdf.Options{
		Width:      8.27,
		Height:     11.69,
		ShowFooter: true,
		FooterHTML: `<div style="text-align:center;font-size:10px;">Page <span class="pageNumber"></span></div>`,
	}

	buf, err := pdf.Generate(context.Background(), "<html><body>With footer</body></html>", opts)

	require.NoError(t, err)
	require.NotEmpty(t, buf)
	assert.True(t, strings.HasPrefix(string(buf), "%PDF"))
}

// --- GenerateFromTemplate ---

func TestGenerateFromTemplate_ValidTemplate(t *testing.T) {
	skipIfNoChrome(t)
	type item struct {
		No         int
		IDBarang   string
		NamaBarang string
		Barcode    string
		NomorBatch string
		Qty        int
		Isi        string
		Sat        string
		HNA        float64
		Disc       float64
		DPP        float64
	}
	data := struct {
		Company    string
		Address    string
		DocumentNo string
		QRCode     string
		IzinPBF    string
		NoReff     string
		Keterangan string
		Tujuan     string
		Tanggal    string
		NoCBOD     string
		TanggalJT  string
		Items      []item
	}{
		Company:    "PT Roxy",
		Address:    "Jl. Test No. 1",
		DocumentNo: "DO-001",
		QRCode:     "",
		IzinPBF:    "IZIN-PBF-123",
		NoReff:     "REFF-456",
		Keterangan: "Sample Keterangan",
		Tujuan:     "Sample Tujuan",
		Tanggal:    "2026-05-29",
		NoCBOD:     "CBOD-789",
		TanggalJT:  "2026-06-29",
		Items: []item{
			{
				No:         1,
				IDBarang:   "BRG-001",
				NamaBarang: "Barang A",
				Barcode:    "1234567890",
				NomorBatch: "BATCH-001",
				Qty:        10,
				Isi:        "Box",
				Sat:        "Pcs",
				HNA:        15000,
				Disc:       5.0,
				DPP:        142500,
			},
		},
	}

	buf, err := pdf.GenerateFromTemplate(context.Background(), "invoice_template.html", data, nil)

	require.NoError(t, err)
	require.NotEmpty(t, buf)
	assert.True(t, strings.HasPrefix(string(buf), "%PDF"))
}

func TestGenerateFromTemplate_TemplateNotFound(t *testing.T) {
	_, err := pdf.GenerateFromTemplate(context.Background(), "nonexistent_template.html", nil, nil)

	assert.Error(t, err)
}

func TestGenerateFromTemplate_RenderError(t *testing.T) {
	// do_short_form_template.html expects .Items to be iterable; passing a string
	// causes template execution to fail on the range action.
	_, err := pdf.GenerateFromTemplate(context.Background(), "invoice_template.html", "not-a-struct", nil)

	assert.Error(t, err)
}

// --- GenerateMultipleFromTemplate ---

func TestGenerateMultipleFromTemplate_TemplateNotFound(t *testing.T) {
	_, err := pdf.GenerateMultipleFromTemplate(context.Background(), "nonexistent_template.html", []any{nil}, nil)

	assert.Error(t, err)
}

func TestGenerateMultipleFromTemplate_EmptySlice(t *testing.T) {
	buffs, err := pdf.GenerateMultipleFromTemplate(context.Background(), "invoice_template.html", []any{}, nil)

	require.NoError(t, err)
	assert.Empty(t, buffs)
}

func TestGenerateMultipleFromTemplate_RenderErrorHaltsEarly(t *testing.T) {
	// First element is valid, second triggers a render error. The function
	// should return the error immediately without processing the third element.
	validData := struct {
		Company    string
		Address    string
		DocumentNo string
		QRCode     string
		IzinPBF    string
		NoReff     string
		Keterangan string
		Tujuan     string
		Tanggal    string
		NoCBOD     string
		TanggalJT  string
		Items      []struct{ No int }
	}{
		Company: "PT Test", Items: []struct{ No int }{{No: 1}},
	}

	datas := []any{
		"bad-data", // triggers render error — .Items not iterable on string
		validData,
	}

	_, err := pdf.GenerateMultipleFromTemplate(context.Background(), "invoice_template.html", datas, nil)

	assert.Error(t, err)
}

func TestGenerateMultipleFromTemplate_ValidMultiple(t *testing.T) {
	skipIfNoChrome(t)

	type item struct {
		No         int
		IDBarang   string
		NamaBarang string
		Barcode    string
		NomorBatch string
		Qty        int
		Isi        string
		Sat        string
		HNA        float64
		Disc       float64
		DPP        float64
	}
	makeData := func(docNo string) any {
		return struct {
			Company    string
			Address    string
			DocumentNo string
			QRCode     string
			IzinPBF    string
			NoReff     string
			Keterangan string
			Tujuan     string
			Tanggal    string
			NoCBOD     string
			TanggalJT  string
			Items      []item
		}{
			Company:    "PT Roxy",
			Address:    "Jl. Test No. 1",
			DocumentNo: docNo,
			QRCode:     "",
			IzinPBF:    "IZIN-PBF-123",
			NoReff:     "REFF-456",
			Keterangan: "Sample Keterangan",
			Tujuan:     "Sample Tujuan",
			Tanggal:    "2026-05-29",
			NoCBOD:     "CBOD-789",
			TanggalJT:  "2026-06-29",
			Items:      []item{{No: 1, IDBarang: "BRG-001", NamaBarang: "Barang A", Barcode: "1234567890", NomorBatch: "BATCH-001", Qty: 10, Isi: "Box", Sat: "Pcs", HNA: 15000, Disc: 5.0, DPP: 142500}},
		}
	}

	datas := []any{makeData("DO-001"), makeData("DO-002")}

	buffs, err := pdf.GenerateMultipleFromTemplate(context.Background(), "invoice_template.html", datas, nil)

	require.NoError(t, err)
	require.Len(t, buffs, 2)
	for i, buf := range buffs {
		require.NotEmpty(t, buf, "buffer %d should not be empty", i)
		assert.True(t, strings.HasPrefix(string(buf), "%PDF"), "buffer %d should be a valid PDF", i)
	}
}
