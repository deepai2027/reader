package normalize

import (
	"fmt"
	"net"
	"net/url"
	"strings"

	"github.com/weppos/publicsuffix-go/publicsuffix"
)

// Normalized is the result of normalizing a raw URL string.
type Normalized struct {
	URL       string // normalized, canonical form
	Domain    string // empty for an IP-address host or an unregistrable host
	Subdomain string // empty if there is none
	Suffix    string // empty for an IP-address host
	Port      string // empty if none, or if it's the scheme's default port
}


func URL(raw string) (Normalized, error) {
	candidate := raw
	if !strings.Contains(candidate, "://") {
		candidate = "http://" + candidate
	}

	parsed, err := url.Parse(candidate)
	if err != nil {
		return Normalized{}, fmt.Errorf("normalize: parse %q: %w", raw, err)
	}
	if parsed.Host == "" {
		return Normalized{}, fmt.Errorf("normalize: %q has no host", raw)
	}

	scheme := strings.ToLower(parsed.Scheme)
	host := strings.ToLower(parsed.Hostname())
	port := parsed.Port()
	if isDefaultPort(scheme, port) {
		port = ""
	}

	hostport := host
	if port != "" {
		hostport = net.JoinHostPort(host, port)
	}

	path := parsed.Path
	if path == "/" {
		path = ""
	}

	normalizedURL := scheme + "://" + hostport + path
	if parsed.RawQuery != "" {
		normalizedURL += "?" + parsed.RawQuery
	}

	result := Normalized{URL: normalizedURL, Port: port}

	if ip := net.ParseIP(host); ip != nil {
		return result, nil // IP-address host: no domain/subdomain/suffix.
	}

	domainName, err := publicsuffix.ParseFromListWithOptions(publicsuffix.DefaultList, host, &publicsuffix.FindOptions{
		IgnorePrivate: true,
	})
	if err != nil {
		// Unregistrable host (e.g. single-label host like "localhost") -
		// leave domain/subdomain/suffix empty rather than fail normalization.
		return result, nil
	}

	result.Suffix = domainName.TLD
	if domainName.SLD != "" {
		result.Domain = domainName.SLD + "." + domainName.TLD
	}
	result.Subdomain = stripWWWPrefix(domainName.TRD)

	return result, nil
}

func stripWWWPrefix(subdomain string) string {
	if subdomain == "www" {
		return ""
	}
	return strings.TrimPrefix(subdomain, "www.")
}

func isDefaultPort(scheme, port string) bool {
	switch {
	case scheme == "http" && port == "80":
		return true
	case scheme == "https" && port == "443":
		return true
	default:
		return false
	}
}
