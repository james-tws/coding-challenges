package names

import "testing"

func TestSameNames(t *testing.T) {
	// Every pair must normalise to the same name (README 2.2.1).
	pairs := [][2]string{
		{"Quận 1", "Q.1"},
		{"Quận 1", "Q. 1"},
		{"Quận 1", "q 1"},
		{"Quận 1", "QUẬN 1"},
		{"Quận 1", "  Quận   1 "},
		{"Quận 1", "Quận\t1"},
		{"Hồ Chí Minh", "TP Hồ Chí Minh"},
		{"Hồ Chí Minh", "TP. Hồ Chí Minh"},
		{"Hồ Chí Minh", "tp.Hồ Chí Minh"},
		{"Hồ Chí Minh", "Thành phố Hồ Chí Minh"},
		{"Hồ Chí Minh", "THÀNH PHỐ HỒ CHÍ MINH"},
		{"Hồ Chí Minh", "hồ chí minh"},
		{"Đồng Nai", "ĐỒNG NAI"},
		{"Đồng Nai", "Tỉnh Đồng Nai"},
		{"Bến Nghé", "Phường Bến Nghé"},
		{"Bến Nghé", "P. Bến Nghé"},
		{"Bến Nghé", "P.Bến Nghé"},
		{"Thuận An", "Thị xã Thuận An"},
		{"Thuận An", "TX. Thuận An"},
		{"Thuận An", "tx Thuận An"},
		{"Hoàn Kiếm", "Huyện Hoàn Kiếm"},
		{"Hoàn Kiếm", "H. Hoàn Kiếm"},
		{"Phú Cường", "Xã Phú Cường"},
		{"Phú Cường", "X. Phú Cường"},
		{"Phú Cường", "Thị trấn Phú Cường"},
		{"Phú Cường", "TT Phú Cường"},
		{"Thủ Dầu Một", "TP. Thủ Dầu Một"},
		// NFD input equals NFC data (ồ = o + combining circumflex + combining grave).
		{"Hồ Chí Minh", "Hồ Chí Minh"},
		{"Đà Nẵng", "Đà Nẵng"},
	}
	for _, p := range pairs {
		if a, b := Normalize(p[0]), Normalize(p[1]); a != b {
			t.Errorf("%q → %q but %q → %q; want the same name", p[0], a, p[1], b)
		}
	}
}

func TestDifferentNames(t *testing.T) {
	pairs := [][2]string{
		{"Q1", "1"},               // a prefix needs a dot or a space after it
		{"HCM", "Hồ Chí Minh"},    // no abbreviations
		{"Hà Nội", "à Nội"},       // H is a prefix only before a dot or a space
		{"Huế", "uế"},             // same
		{"Quận 1", "Quận 7"},      //
		{"TP. Quận 1", "1"},       // only one prefix is dropped
		{"Phường 1", "Phường 12"}, //
		{"Xã Xuân", "Xuân Xã"},    //
		{"Tân Phong", "Tân Phú"},  //
		{"Bà Rịa", "Bà Rịa - Vũng Tàu"},
	}
	for _, p := range pairs {
		if a, b := Normalize(p[0]), Normalize(p[1]); a == b {
			t.Errorf("%q and %q both → %q; want different names", p[0], p[1], a)
		}
	}
}

func TestNormalizeResult(t *testing.T) {
	cases := map[string]string{
		"Quận 1":                   "1",
		"TP. Quận 1":               "quận 1",
		"  Thành phố  Hồ Chí Minh": "hồ chí minh",
		"Hà Nội":                   "hà nội",
		"Q1":                       "q1",
		"Bà Rịa - Vũng Tàu":        "bà rịa - vũng tàu",
		"":                         "",
		"   ":                      "",
	}
	for in, want := range cases {
		if got := Normalize(in); got != want {
			t.Errorf("Normalize(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestEveryPrefixNeedsADotOrASpace(t *testing.T) {
	prefixes := []string{"Tỉnh", "Thành phố", "TP", "Quận", "Q", "Huyện", "H", "Thị xã", "TX", "Phường", "P", "Xã", "X", "Thị trấn", "TT"}
	for _, p := range prefixes {
		for _, sep := range []string{" ", ".", ". ", " . "} {
			if got := Normalize(p + sep + "Ba Đình"); got != "ba đình" {
				t.Errorf("%q: got %q, want %q", p+sep+"Ba Đình", got, "ba đình")
			}
		}
		if got := Normalize(p + "Ba"); got == "ba" {
			t.Errorf("%q: a prefix with nothing after it must stay", p+"Ba")
		}
	}
}
