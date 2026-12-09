package template_enums

// EmailProductsSource selects where a products email block takes its products.
type EmailProductsSource string

const (
	EmailProductsSourceSKUs      EmailProductsSource = "skus"
	EmailProductsSourceSelection EmailProductsSource = "selection"
	EmailProductsSourceBrand     EmailProductsSource = "brand"
)

// IsValid reports whether the value is a supported EmailProductsSource.
func (v EmailProductsSource) IsValid() bool {
	switch v {
	case EmailProductsSourceSKUs, EmailProductsSourceSelection, EmailProductsSourceBrand:
		return true
	}
	return false
}

// String returns the wire value.
func (v EmailProductsSource) String() string { return string(v) }
