package phone

import "strconv"

// A Type is the kind of line a number belongs to.
type Type int

// The values match libphonenumber's PhoneNumberType.
const (
	TypeFixedLine Type = iota
	TypeMobile
	TypeFixedLineOrMobile
	TypeTollFree
	TypePremiumRate
	TypeSharedCost
	TypeVoIP
	TypePersonalNumber
	TypePager
	TypeUAN
	TypeVoicemail
	TypeUnknown
)

var typeNames = [...]string{
	TypeFixedLine:         "fixed_line",
	TypeMobile:            "mobile",
	TypeFixedLineOrMobile: "fixed_line_or_mobile",
	TypeTollFree:          "toll_free",
	TypePremiumRate:       "premium_rate",
	TypeSharedCost:        "shared_cost",
	TypeVoIP:              "voip",
	TypePersonalNumber:    "personal_number",
	TypePager:             "pager",
	TypeUAN:               "uan",
	TypeVoicemail:         "voicemail",
	TypeUnknown:           "unknown",
}

// String returns the name PHP accepts, in lower case, such as "fixed_line".
func (t Type) String() string {
	if t < 0 || int(t) >= len(typeNames) {
		return "Type(" + strconv.Itoa(int(t)) + ")"
	}
	return typeNames[t]
}
