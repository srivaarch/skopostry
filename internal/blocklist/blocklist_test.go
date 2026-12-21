package blocklist

import "testing"

func TestBlocked(t *testing.T) {

	bl := New()
	bl.Add("example.com")
	bl.Add("Tracker.NET.")

	tests := []struct {
		name   string
		domain string
		want   bool
	}{
		{"exact match", "example.com", true},
		{"subdomain", "ads.example.com", true},
		{"deep subdomain", "a.b.c.example.com", true},
		{"trailing dot", "example.com.", true},
		{"mixed case", "ExAmPlE.CoM", true},
		{"entry was normalized", "x.tracker.net", true},
		{"lookalike suffix", "notexample.com", false},
		{"parent not blocked", "com", false},
		{"different tld", "example.org", false},
		{"empty string", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := bl.Blocked(tt.domain); got != tt.want {
				t.Errorf("Blocked(%q) = %v, want %v", tt.domain, got, tt.want)
			}
		})
	}
}

func TestEmptyAdd(t *testing.T) {
	bl := New()
	bl.Add("")
	bl.Add(".")
	if bl.Blocked("example.com") {
		t.Error("Empty entry addition cannot block other domains")
	}
}
