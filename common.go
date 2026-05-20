package africastalking

// URLs holds all Africa's Talking endpoint URLs for the current environment.
type URLs struct {
	Base          string
	CheckoutToken string
	AuthToken     string
	User          string
	SMS           string
	Airtime       string
	Voice         string
	MobileData    string
	Content       string
	Insights      string
	Chat          string
}

const (
	baseDomain        = "africastalking.com"
	baseSandboxDomain = "sandbox.africastalking.com"
)

// BuildURLs returns the set of endpoints for production or sandbox.
func BuildURLs(sandbox bool) URLs {
	domain := baseDomain
	if sandbox {
		domain = baseSandboxDomain
	}
	base := "https://api." + domain + "/version1"
	content := "https://content." + baseDomain + "/version1"
	if sandbox {
		// Sandbox quirk: content URL collapses to base.
		content = base
	}
	return URLs{
		Base:          base,
		CheckoutToken: "https://api." + domain + "/checkout/token/create",
		AuthToken:     "https://api." + domain + "/auth-token/generate",
		User:          base + "/user",
		SMS:           base + "/messaging",
		Airtime:       base + "/airtime/send",
		Voice:         "https://voice." + domain,
		MobileData:    "https://bundles." + domain,
		Content:       content,
		Insights:      "https://insights." + domain,
		Chat:          "https://chat." + domain,
	}
}
