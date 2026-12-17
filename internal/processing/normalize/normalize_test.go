package normalize

import "testing"

func TestURL_SchemeLessDefaultsToHTTP(t *testing.T) {
	n, err := URL("example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n.URL != "http://example.com" {
		t.Errorf("URL = %q, want %q", n.URL, "http://example.com")
	}
}

func TestURL_UppercaseHostLowercased(t *testing.T) {
	n, err := URL("http://EXAMPLE.COM")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n.URL != "http://example.com" {
		t.Errorf("URL = %q, want lowercased host", n.URL)
	}
}

func TestURL_TrailingSlashStripped(t *testing.T) {
	withSlash, err := URL("http://example.com/")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	withoutSlash, err := URL("http://example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if withSlash.URL != withoutSlash.URL {
		t.Errorf("%q != %q, want trailing slash normalized away", withSlash.URL, withoutSlash.URL)
	}
}

func TestURL_ExplicitDefaultPortStripped(t *testing.T) {
	n, err := URL("http://example.com:80")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n.Port != "" {
		t.Errorf("Port = %q, want empty (default port stripped)", n.Port)
	}
	if n.URL != "http://example.com" {
		t.Errorf("URL = %q, want default port removed from normalized form", n.URL)
	}
}

func TestURL_ExplicitNonDefaultPortKept(t *testing.T) {
	n, err := URL("http://example.com:8080")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n.Port != "8080" {
		t.Errorf("Port = %q, want %q", n.Port, "8080")
	}
	if n.URL != "http://example.com:8080" {
		t.Errorf("URL = %q, want non-default port kept", n.URL)
	}
}

func TestURL_MultiPartSuffix(t *testing.T) {
	n, err := URL("https://www.example.co.uk")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n.Domain != "example.co.uk" {
		t.Errorf("Domain = %q, want %q", n.Domain, "example.co.uk")
	}
	if n.Subdomain != "" {
		t.Errorf("Subdomain = %q, want empty (www prefix excluded)", n.Subdomain)
	}
	if n.Suffix != "co.uk" {
		t.Errorf("Suffix = %q, want %q", n.Suffix, "co.uk")
	}
}

func TestURL_IPAddressHostHasNoDomainParts(t *testing.T) {
	n, err := URL("http://192.168.1.10")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n.Domain != "" || n.Subdomain != "" || n.Suffix != "" {
		t.Errorf("got Domain=%q Subdomain=%q Suffix=%q, want all empty for an IP host",
			n.Domain, n.Subdomain, n.Suffix)
	}
}

func TestURL_UserinfoDroppedFromNormalizedForm(t *testing.T) {
	n, err := URL("http://user:pass@example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n.URL != "http://example.com" {
		t.Errorf("URL = %q, want userinfo stripped", n.URL)
	}
}

func TestURL_NoHostIsAnError(t *testing.T) {
	_, err := URL("http://")
	if err == nil {
		t.Fatal("expected an error for a URL with no host")
	}
}

func TestURL_PrivateSuffixTreatedAsDomain(t *testing.T) {
	n, err := URL("https://it.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n.Domain != "it.com" || n.Subdomain != "" || n.Suffix != "com" {
		t.Errorf("got Domain=%q Subdomain=%q Suffix=%q, want Domain=%q Subdomain=%q Suffix=%q",
			n.Domain, n.Subdomain, n.Suffix, "it.com", "", "com")
	}

	sub, err := URL("https://sub.it.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sub.Domain != "it.com" || sub.Subdomain != "sub" || sub.Suffix != "com" {
		t.Errorf("got Domain=%q Subdomain=%q Suffix=%q, want Domain=%q Subdomain=%q Suffix=%q",
			sub.Domain, sub.Subdomain, sub.Suffix, "it.com", "sub", "com")
	}
}

func TestURL_SingleLabelHostHasNoDomainParts(t *testing.T) {
	n, err := URL("http://localhost:8080")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if n.Domain != "" || n.Subdomain != "" || n.Suffix != "" {
		t.Errorf("got Domain=%q Subdomain=%q Suffix=%q, want all empty for single-label host",
			n.Domain, n.Subdomain, n.Suffix)
	}
}

func TestURL_WWWExcludedFromSubdomain(t *testing.T) {
	cases := []struct {
		raw       string
		wantURL   string
		domain    string
		subdomain string
		suffix    string
	}{
		{"https://www.google.com", "https://www.google.com", "google.com", "", "com"},
		{"https://www.api.google.com", "https://www.api.google.com", "google.com", "api", "com"},
		{"https://www2.google.com", "https://www2.google.com", "google.com", "www2", "com"},
		{"https://api.www.google.com", "https://api.www.google.com", "google.com", "api.www", "com"},
	}
	for _, tc := range cases {
		n, err := URL(tc.raw)
		if err != nil {
			t.Fatalf("URL(%q) unexpected error: %v", tc.raw, err)
		}
		if n.URL != tc.wantURL || n.Domain != tc.domain || n.Subdomain != tc.subdomain || n.Suffix != tc.suffix {
			t.Errorf("URL(%q) = {URL:%q Domain:%q Subdomain:%q Suffix:%q}, want {URL:%q Domain:%q Subdomain:%q Suffix:%q}",
				tc.raw, n.URL, n.Domain, n.Subdomain, n.Suffix,
				tc.wantURL, tc.domain, tc.subdomain, tc.suffix)
		}
	}
}
