package service

import "testing"

func TestNormalizeWalletTokenBaseURL(t *testing.T) {
	cases := map[string]string{
		" HTTPS://EXAMPLE.COM/// ":         "https://example.com",
		"https://Example.com/v1///":        "https://example.com/v1",
		"https://Example.com/api/v1":       "https://example.com/api/v1",
		"http://Example.com:3000/Relay/":   "http://example.com:3000/Relay",
		"https://[2001:DB8::1]:8443/v1/":   "https://[2001:db8::1]:8443/v1",
		"https://example.com/a%2Fb/":       "https://example.com/a%2Fb",
		"https://example.com/v1/?region=a": "https://example.com/v1?region=a",
	}
	for raw, want := range cases {
		t.Run(raw, func(t *testing.T) {
			got, err := NormalizeWalletTokenBaseURL(raw)
			if err != nil || got != want {
				t.Fatalf("got %q, %v, want %q", got, err, want)
			}
		})
	}
	for _, raw := range []string{"", "example.com", "https:///v1", "ftp://example.com", "https://user:password@example.com", "https://example.com/#secret", "https://example.com:bad/"} {
		t.Run(raw, func(t *testing.T) {
			if _, err := NormalizeWalletTokenBaseURL(raw); err == nil {
				t.Fatal("expected invalid URL")
			}
		})
	}
}

func TestDisplayWalletTokenBaseURLOmitsQueryParameters(t *testing.T) {
	got := DisplayWalletTokenBaseURL("https://example.com/v1?tenant=private&access_token=secret")
	if got != "https://example.com/v1" {
		t.Fatalf("DisplayWalletTokenBaseURL() = %q, want query-free URL", got)
	}
}
