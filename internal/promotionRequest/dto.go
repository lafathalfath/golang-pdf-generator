package promotionrequest

type Periode struct {
	Start string
	End   string
}

type OutletBrandingItem struct {
	No           int
	Branding     string
	Periode      Periode
	JumlahApotek int
	NamaOutlet   string
	Biaya        string
	Keterangan   string
}

type RequestedPromotion struct {
	No         int
	NamaProduk string
	Periode    Periode
	Jumlah     int
	NamaOutlet string
	Biaya      string
	Keterangan string
}

type MediaPromo struct {
	Name    string
	Checked bool
}

type SignBox struct {
	Title   string
	Nama    string
	Jabatan string
}

type PromotionRequestFormData struct {
	NomorForm string

	NomorPengajuanPemohon  string
	NamaPrincipalPemohon   string
	NamaDistributorPemohon string
	AlamatKantorPemohon    string
	PICPemohon             string
	JabatanPemohon         string
	TelpKantorPemohon      string
	EmailPemohon           string

	ListMediaPromo    []MediaPromo
	ListPromoDiajukan []RequestedPromotion

	DiajukanOleh  SignBox
	DisetujuiOleh SignBox
	DiketahuiOleh []SignBox

	ListOutletBranding []OutletBrandingItem
}
