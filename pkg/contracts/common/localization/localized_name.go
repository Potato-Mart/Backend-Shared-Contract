package localization

// LocalizedName records a name together with the language it is written in.
// Language should use a BCP 47 language tag such as "en", "zh-TW", or "ja".
//
// Several records carry an optional list of these beside a single-language name
// (names beside name, product_names beside product_name, supplier_names beside
// supplier_name). In all of them:
//   - the single string is unchanged. It stays the primary name, and it is the
//     fallback for older clients and for a language the list does not have;
//   - the list holds at most one name per language, and is absent when no names
//     by language are known;
//   - on an order, purchase, receipt or packing line it is a snapshot like the
//     string beside it: the names when the line was captured, which a later
//     rename of the product or supplier does not rewrite;
//   - product names come in the order of the product: ProductContent.Name first,
//     then ProductLocalization.OtherNames.
type LocalizedName struct {
	Language string `json:"language"`
	Name     string `json:"name"`
}
