package fixture

import "testing"

func TestDenyPatternRejectsIPv4WithoutExtraPattern(t *testing.T) {
	deny, err := denyPattern("")
	if err != nil {
		t.Fatal(err)
	}
	if got := deny.FindString("addr 192.0.2.17 here"); got != "192.0.2.17" {
		t.Errorf("FindString = %q, want the IP address", got)
	}
	if got := deny.FindString("tegra264 p3834-0008"); got != "" {
		t.Errorf("FindString = %q, want no match", got)
	}
}

func TestDenyPatternAddsExtraPattern(t *testing.T) {
	deny, err := denyPattern(`site-a|box-\d`)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"site-a", "box-7", "10.0.0.1"} {
		if deny.FindString(s) == "" {
			t.Errorf("%q not rejected", s)
		}
	}
}

func TestDenyPatternRejectsInvalidExtraPattern(t *testing.T) {
	if _, err := denyPattern(`(`); err == nil {
		t.Error("want an error for an invalid pattern")
	}
}
