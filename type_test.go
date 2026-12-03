package phone_test

import (
	"testing"

	"github.com/nyaruka/phonenumbers/v2"

	phone "github.com/f4llenz/laravel-phone-go"
)

func TestType(t *testing.T) {
	t.Parallel()
	tests := []struct {
		typ      phone.Type
		upstream phonenumbers.PhoneNumberType
		name     string
	}{
		{phone.TypeFixedLine, phonenumbers.FIXED_LINE, "fixed_line"},
		{phone.TypeMobile, phonenumbers.MOBILE, "mobile"},
		{phone.TypeFixedLineOrMobile, phonenumbers.FIXED_LINE_OR_MOBILE, "fixed_line_or_mobile"},
		{phone.TypeTollFree, phonenumbers.TOLL_FREE, "toll_free"},
		{phone.TypePremiumRate, phonenumbers.PREMIUM_RATE, "premium_rate"},
		{phone.TypeSharedCost, phonenumbers.SHARED_COST, "shared_cost"},
		{phone.TypeVoIP, phonenumbers.VOIP, "voip"},
		{phone.TypePersonalNumber, phonenumbers.PERSONAL_NUMBER, "personal_number"},
		{phone.TypePager, phonenumbers.PAGER, "pager"},
		{phone.TypeUAN, phonenumbers.UAN, "uan"},
		{phone.TypeVoicemail, phonenumbers.VOICEMAIL, "voicemail"},
		{phone.TypeUnknown, phonenumbers.UNKNOWN, "unknown"},
		{phone.Type(12), 12, "Type(12)"},
		{phone.Type(-1), -1, "Type(-1)"},
	}
	for _, tt := range tests {
		if int(tt.typ) != int(tt.upstream) {
			t.Errorf("%s = %d, nyaruka has %d", tt.name, int(tt.typ), int(tt.upstream))
		}
		if got := tt.typ.String(); got != tt.name {
			t.Errorf("Type(%d).String() = %q, want %q", int(tt.typ), got, tt.name)
		}
	}
}
