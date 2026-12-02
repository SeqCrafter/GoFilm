package util

import (
	"net/url"
	"strings"
	"testing"
)

func TestBuildRequestURLPreservesQuery(t *testing.T) {
	uri, err := BuildRequestURL(JuliangAPIURL+"?sample=a%2Bb&tag=one&tag=two&pg=9&limit=25", url.Values{"ac": {"detail"}, "pg": {"2"}, "h": {"168"}})
	if err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse(uri)
	q := u.Query()
	if q.Get("sample") != "a+b" || q.Get("ac") != "detail" || q.Get("pg") != "2" || q.Get("limit") != "25" || len(q["tag"]) != 2 {
		t.Fatalf("query lost: %s", uri)
	}
	if strings.Count(uri, "?") != 1 {
		t.Fatal(uri)
	}
	defaults, err := BuildRequestURL(JuliangAPIURL, nil)
	if err != nil || !strings.Contains(defaults, "limit=100") {
		t.Fatalf("default limit: %s %v", defaults, err)
	}
}

func TestJuliangParameterBounds(t *testing.T) {
	for _, query := range []string{"h=0", "h=-1", "h=169", "h=bad", "limit=0", "limit=101", "limit=bad", "ids=" + strings.Repeat("1,", 50) + "1"} {
		if _, err := BuildRequestURL(JuliangAPIURL+"?"+query, nil); err == nil {
			t.Errorf("accepted %s", query)
		}
	}
	for _, query := range []string{"h=1&limit=1", "h=168&limit=100", "ids=" + strings.Repeat("1,", 49) + "1"} {
		if _, err := BuildRequestURL(JuliangAPIURL+"?"+query, nil); err != nil {
			t.Errorf("rejected %s: %v", query, err)
		}
	}
	// Other configured providers keep their existing parameter conventions.
	if _, err := BuildRequestURL("https://example.invalid/api?h=999&limit=200", nil); err != nil {
		t.Fatal(err)
	}
}
