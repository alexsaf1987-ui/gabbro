package domain

// Product — товар из каталога (§8, §9).
// PriceBYNMinor — цена без НДС за 1 м² (ввод в админке); PriceBYNVATMinor — цена покупателя
// с НДС, вычисляется из ставки настройки vat_rate_percent (D-039) методом WithVATRate.
type Product struct {
	ID               int64
	Name             string
	SizeMM           string
	PcsPerM2         int
	WeightPerM2      float64
	PriceBYNMinor    int64
	PriceBYNVATMinor int64
	Description      string
	IsActive         bool
	Images           []ProductImage
}

// WithVATRate возвращает копию товара с вычисленной ценой с НДС по ставке percent
// (целое 0…100): round_half_up(price_byn_minor × (100 + percent) / 100) (§4, D-039).
func (p Product) WithVATRate(percent int64) Product {
	p.PriceBYNVATMinor = NewFromMinor(p.PriceBYNMinor).WithVATPercent(percent).Minor()
	return p
}

// ProductImage — изображение товара.
type ProductImage struct {
	ID        int64
	FilePath  string
	MimeType  string
	SizeBytes int
	AltText   *string
	SortOrder int
}
