package blocklist

import (
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		blocked []string
		allowed []string
	}{
		{"normal domains", "ads.example.com\ntracker.net\n", []string{"ads.example.com", "x.tracker.net"}, []string{"example.com", "net"}},
		{"blanks and comments", "# header\n\nads.example.com # inline\n		\n", []string{"ads.example.com"}, []string{"example.com", "header"}},
		{"hosts format", "0.0.0.0 ads.example.com\n127.0.0.1 tracker.net\n", []string{"ads.example.com", "tracker.net"}, []string{"example.com"}},
		{"hosts with multiple names", "0.0.0.0 a.example.com b.example.org", []string{"a.example.com", "b.example.org"}, []string{"example.com"}},
		{"ignored IP-only entries", "0.0.0.0 0.0.0.0\n127.0.0.1\n", nil, []string{"example.com", "0.0.0.0"}},
		{"windows line endings", "ads.example.com\r\ntracker.net\r\n", []string{"ads.example.com", "tracker.net"}, nil},
		{"case sensitivity and trailing dots", "ADS.Example.COM.\n", []string{"ads.example.com"}, nil},
		{"ignored reserved names with case", "127.0.0.1 LOCALHOST\n::1 ip6-localhost\n127.0.0.1 localhost.localdomain\n", nil, []string{"localhost", "localhost.localdomain"}},
		{"ignored single label entries", "com\nnet\n", nil, []string{"example.com", "example.net"}},
		{"empty input", "", nil, []string{"example.com", "com"}},
		{"junk", "# a\n\n	\n", nil, []string{"example.com"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			bl, err := Parse(strings.NewReader(tt.input))
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			for _, d := range tt.blocked {
				if !bl.Blocked(d) {
					t.Errorf("Blocked(%q) = false, wanted true", d)
				}
			}
			for _, d := range tt.allowed {
				if bl.Blocked(d) {
					t.Errorf("Blocked(%q) = true, wanted false", d)
				}
			}
		})
	}
}
