package ads

// AdPromotedApp names the app a new Meta app-promotion ad set promotes: the
// app's platform identifier and its store listing. Both are public
// identifiers, never facts about a person.
type AdPromotedApp struct {
	ApplicationID  string `json:"application_id,omitempty"`
	ObjectStoreURL string `json:"object_store_url,omitempty"`
}
