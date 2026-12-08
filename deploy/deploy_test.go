package deploy

import (
	"strings"
	"testing"
)

func TestCaddySite(t *testing.T) {
	s, err := CaddySite("ops.my-site.com", "")
	if err != nil || !strings.Contains(s, "\nops.my-site.com {\n") || strings.Contains(s, "\nops.example.com {") {
		t.Fatalf("site: %v\n%s", err, s)
	}
	if !strings.Contains(s, "reverse_proxy 127.0.0.1:8090\n") {
		t.Fatalf("default upstream:\n%s", s)
	}
	for _, bad := range []string{"", "localhost", "a b.com", "x.com {\n}\nevil.com", "-x.com", "x.com/", strings.Repeat("a", 64) + ".com"} {
		if _, err := CaddySite(bad, ""); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	s, err = CaddySite("ops.my-site.com", "127.0.0.1:23456")
	if err != nil || !strings.Contains(s, "reverse_proxy 127.0.0.1:23456\n") {
		t.Fatalf("upstream: %v\n%s", err, s)
	}
	for _, bad := range []string{"0.0.0.0:80", "example.com:80", "127.0.0.1:80\nevil", "127.0.0.1"} {
		if _, err := CaddySite("ops.my-site.com", bad); err == nil {
			t.Errorf("accepted upstream %q", bad)
		}
	}
}
