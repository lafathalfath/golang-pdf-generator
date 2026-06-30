package promotionrequest

import (
	"context"
	pkgerrors "golangpdf/pkg/errors"
	"golangpdf/pkg/pdf"
	"strings"
	"time"

	"github.com/rs/zerolog/log"
)

type IPromotionRequestService interface{
	PrintForm(ctx context.Context) ([]byte, string, error)
}

type PromotionRequestService struct {
	repo IPromotionRequestRepository
}

func NewPromotionRequestService(repo IPromotionRequestRepository) IPromotionRequestService {
	return &PromotionRequestService{repo: repo}
}

func (s *PromotionRequestService) PrintForm(ctx context.Context) ([]byte, string, error) {
	data := PromotionRequestFormData{
		NomorForm:              "FPS/BSD/2025",
		NomorPengajuanPemohon:  "",
		NamaPrincipalPemohon:   "PT. Radiant Group",
		NamaDistributorPemohon: "PT. Radiant Group",
		AlamatKantorPemohon:    "Jl. Panjang no 81 blok A - B Duri Kepa, Jakarta Barat",
		PICPemohon:             "Syarif Hidayat",
		JabatanPemohon:         "Area Sales Supervisor",
		TelpKantorPemohon:      "+62 8777 164 1657",
		EmailPemohon:           "syarif.hidayat@nutrindo.com",

		ListMediaPromo: []MediaPromo{
			{Name: "SPG/SPB (Stay/Mobile) / Instore", Checked: false},
			{Name: "End Gondola/Shelving/Wall Unit/Gondola", Checked: true},
			{Name: "Brosur/Poster/Hanging Mobile", Checked: false},
			{Name: "CDC/Check On Counter", Checked: false},
			{Name: "Neon Box/Visual Merchandiser/TVC", Checked: false},
			{Name: "Clip Strip/Data Strip/Wobler", Checked: true},
			{Name: "Sticker Wallpaper", Checked: true},
			{Name: "Support Outing", Checked: false},
		},

		ListPromoDiajukan: []RequestedPromotion{
			{
				No:         1,
				NamaProduk: "Branding, Sewa Display (Radiant Group & Vita Shopindo)",
				Periode:    Periode{Start: "Januari 2026", End: "Januari 2027"},
				Jumlah:     45,
				NamaOutlet: "List Outlet Terlampir",
				Biaya:      "Free Partnership",
				Keterangan: "Sesuai Perjanjian Pada Trading Term",
			},
		},

		DiajukanOleh: SignBox{
			Title:   "Pemohon",
			Nama:    "Syarif Hidayat",
			Jabatan: "Area Sales Supervisor",
		},
		DisetujuiOleh: SignBox{
			Title:   "Departemen Business Development",
			Nama:    "",
			Jabatan: "",
		},
		DiketahuiOleh: []SignBox{
			{Title: "Departemen Operasional", Nama: "", Jabatan: ""},
			{Title: "Departemen FAT", Nama: "", Jabatan: ""},
			{Title: "Departemen Purchasing", Nama: "", Jabatan: ""},
			{Title: "", Nama: "", Jabatan: ""},
		},

		ListOutletBranding: []OutletBrandingItem{
			{No: 1, Branding: "Wall Unit, Wood Branding, Back Kasir, Sticker (Natures Plus, Natures Health, Bio Oil, Wellness, No Cough, Nordic, Nutriwell, Nuvita)", Periode: Periode{Start: "Januari 2026", End: "Januari 2027"}, JumlahApotek: 1, NamaOutlet: "Biak", Biaya: "FREE", Keterangan: "Partnership"},
			{No: 2, Branding: "Wall Unit, Wood Branding, Back Kasir, Sticker (Natures Plus, Natures Health, Bio Oil, Wellness, No Cough, Nordic, Nutriwell, Nuvita)", Periode: Periode{Start: "Januari 2026", End: "Januari 2027"}, JumlahApotek: 1, NamaOutlet: "Mangga Besar", Biaya: "FREE", Keterangan: "Partnership"},
			{No: 3, Branding: "Wall Unit, Wood Branding, Back Kasir, Sticker (Natures Plus, Natures Health, Bio Oil, Wellness, No Cough, Nordic, Nutriwell, Nuvita)", Periode: Periode{Start: "Januari 2026", End: "Januari 2027"}, JumlahApotek: 1, NamaOutlet: "Klender", Biaya: "FREE", Keterangan: "Partnership"},
			{No: 4, Branding: "Wall Unit, Wood Branding, Back Kasir, Sticker (Natures Plus, Natures Health, Bio Oil, Wellness, No Cough, Nordic, Nutriwell, Nuvita)", Periode: Periode{Start: "Januari 2026", End: "Januari 2027"}, JumlahApotek: 1, NamaOutlet: "Galaxy", Biaya: "FREE", Keterangan: "Partnership"},
			{No: 5, Branding: "Wall Unit, Wood Branding, Back Kasir, Sticker (Natures Plus, Natures Health, Bio Oil, Wellness, No Cough, Nordic, Nutriwell, Nuvita)", Periode: Periode{Start: "Januari 2026", End: "Januari 2027"}, JumlahApotek: 1, NamaOutlet: "Depok", Biaya: "FREE", Keterangan: "Partnership"},
			{No: 6, Branding: "Wall Unit, Wood Branding, Back Kasir, Sticker (Natures Plus, Natures Health, Bio Oil, Wellness, No Cough, Nordic, Nutriwell, Nuvita)", Periode: Periode{Start: "Januari 2026", End: "Januari 2027"}, JumlahApotek: 1, NamaOutlet: "Jati Baru", Biaya: "FREE", Keterangan: "Partnership"},
			{No: 7, Branding: "Wall Unit, Wood Branding, Back Kasir, Sticker (Natures Plus, Natures Health, Bio Oil, Wellness, No Cough, Nordic, Nutriwell, Nuvita)", Periode: Periode{Start: "Januari 2026", End: "Januari 2027"}, JumlahApotek: 1, NamaOutlet: "Condet", Biaya: "FREE", Keterangan: "Partnership"},
			{No: 8, Branding: "Wall Unit, Wood Branding, Back Kasir, Sticker (Natures Plus, Natures Health, Bio Oil, Wellness, No Cough, Nordic, Nutriwell, Nuvita)", Periode: Periode{Start: "Januari 2026", End: "Januari 2027"}, JumlahApotek: 1, NamaOutlet: "Keamanan", Biaya: "FREE", Keterangan: "Partnership"},
			{No: 9, Branding: "Wall Unit, Wood Branding, Back Kasir, Sticker (Natures Plus, Natures Health, Bio Oil, Wellness, No Cough, Nordic, Nutriwell, Nuvita)", Periode: Periode{Start: "Januari 2026", End: "Januari 2027"}, JumlahApotek: 1, NamaOutlet: "Tanjung Duren", Biaya: "FREE", Keterangan: "Partnership"},
			{No: 10, Branding: "Wall Unit, Wood Branding, Back Kasir, Sticker (Natures Plus, Natures Health, Bio Oil, Wellness, No Cough, Nordic, Nutriwell, Nuvita)", Periode: Periode{Start: "Januari 2026", End: "Januari 2027"}, JumlahApotek: 1, NamaOutlet: "Hasyim Ashari", Biaya: "FREE", Keterangan: "Partnership"},
		},
	}

	pdfBytes, err := pdf.GenerateFromTemplate(ctx, "promotion_request_template.html", data, &pdf.Options{
		Width:        8.27,
		Height:       11.69,
		MarginTop:    0.35,
		MarginBottom: 0.35,
		MarginLeft:   0.4,
		MarginRight:  0.4,
		ShowFooter:   false,
		FooterHTML:   "",
	})
	if err != nil {
		log.Error().Err(err).Msg("failed to generate pdf file")
		return nil, "", pkgerrors.NewErrInternalServer("failed to generate pdf file")
	}
	filename := strings.ReplaceAll(data.NomorForm, "/", "-") + "_" + time.Now().Format("-01-02") + ".pdf"
	return pdfBytes, filename, nil
}
