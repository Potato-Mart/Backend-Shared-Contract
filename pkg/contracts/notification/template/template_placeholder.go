package template

import "github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/notification/template/template_enums"

// TemplatePlaceholder declares one required scalar substitution without a value.
// Schema 1 tokens are {{key}} with keys matching
// [a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)*. There is no evaluation or control flow.
// Money resolves to the common minor-unit/currency value; timestamps are UTC.
// URL values belong only in nontranslatable URL slots. Sensitive classifies
// runtime material; it never authorizes exposure to a translator or preview.
// Notification enforces types, contexts and token preservation before rendering.
//
// A text placeholder token may carry a fallback: {{key|"literal"}}, for
// example {{customer.given_name|"there"}}. The literal is enclosed in double
// quotes, has at most 40 characters, and contains no double quote, brace or
// line break. It is printed when the resolved value is empty or only
// whitespace. The fallback is translatable: each language variant keeps the
// key and may translate the literal. The declared key is the same with or
// without a fallback, and the same key may appear with different fallbacks.
type TemplatePlaceholder struct {
	Key       string                                 `json:"key"`
	ValueType template_enums.TemplatePlaceholderType `json:"value_type"`
	Sensitive bool                                   `json:"sensitive"`
}
