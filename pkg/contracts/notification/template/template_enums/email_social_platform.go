package template_enums

// EmailSocialPlatform identifies the social network of one link in a
// social_links email block. Notification owns the icon drawn for each.
type EmailSocialPlatform string

const (
	EmailSocialPlatformFacebook    EmailSocialPlatform = "facebook"
	EmailSocialPlatformInstagram   EmailSocialPlatform = "instagram"
	EmailSocialPlatformTikTok      EmailSocialPlatform = "tiktok"
	EmailSocialPlatformYouTube     EmailSocialPlatform = "youtube"
	EmailSocialPlatformX           EmailSocialPlatform = "x"
	EmailSocialPlatformLinkedIn    EmailSocialPlatform = "linkedin"
	EmailSocialPlatformXiaohongshu EmailSocialPlatform = "xiaohongshu"
	EmailSocialPlatformThreads     EmailSocialPlatform = "threads"
)

// IsValid reports whether the value is a supported EmailSocialPlatform.
func (v EmailSocialPlatform) IsValid() bool {
	switch v {
	case EmailSocialPlatformFacebook, EmailSocialPlatformInstagram, EmailSocialPlatformTikTok, EmailSocialPlatformYouTube, EmailSocialPlatformX, EmailSocialPlatformLinkedIn, EmailSocialPlatformXiaohongshu, EmailSocialPlatformThreads:
		return true
	}
	return false
}

// String returns the wire value.
func (v EmailSocialPlatform) String() string { return string(v) }
