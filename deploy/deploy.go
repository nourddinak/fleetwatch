// Package deploy holds deployment files that ship inside ops-server, so the installer
// always writes the version that matches the binary it installed.
package deploy

import (
	_ "embed"
	"errors"
	"regexp"
	"strings"
)

//go:embed fleetwatch.caddy
var caddySite string

var domainRe = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?(\.[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?)+$`)

var upstreamRe = regexp.MustCompile(`^(127\.0\.0\.1|localhost|\[::1\]):[0-9]{1,5}$`)

// CaddySite returns fleetwatch.caddy for domain, proxying to upstream (OPS_LISTEN: a
// loopback host:port; "" keeps the default 127.0.0.1:8090).
func CaddySite(domain, upstream string) (string, error) {
	if len(domain) > 253 || !domainRe.MatchString(domain) {
		return "", errors.New("invalid domain: " + domain)
	}
	if upstream == "" {
		upstream = "127.0.0.1:8090"
	}
	if !upstreamRe.MatchString(upstream) {
		return "", errors.New("upstream must be a loopback host:port, got " + upstream)
	}
	s := strings.Replace(caddySite, "\nops.example.com {", "\n"+domain+" {", 1)
	return strings.Replace(s, "reverse_proxy 127.0.0.1:8090", "reverse_proxy "+upstream, 1), nil
}
