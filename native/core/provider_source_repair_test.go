package core

import (
	"reflect"
	"strings"
	"testing"
)

func TestLegacyDiscoveryKeepsRecognizedAPIHosts(t *testing.T) {
	script := `const endpoints=JSON.parse('["https://hgghts.rlkfus.cn","https://d18ka9rqpfd3lo.cloudfront.net","https://4a6xf.com","https://unrelated.example","https://evil-cloudfront.net"]');`
	want := []string{"https://hgghts.rlkfus.cn", "https://d18ka9rqpfd3lo.cloudfront.net", "https://4a6xf.com"}
	if got := parseAPIHosts(script); !reflect.DeepEqual(got, want) {
		t.Fatalf("parseAPIHosts() = %v, want %v", got, want)
	}
	for _, host := range []string{"hgghts.rlkfus.cn", "4a6xf.com", "d18ka9rqpfd3lo.cloudfront.net"} {
		if !isLegacyAPIHostname(host) {
			t.Fatalf("isLegacyAPIHostname(%q) = false", host)
		}
	}
	for _, host := range []string{"evil-cloudfront.net", "cloudfront.net.example", "languodrama.com"} {
		if isLegacyAPIHostname(host) {
			t.Fatalf("isLegacyAPIHostname(%q) = true", host)
		}
	}
}

func TestLegacyBuiltinProtocolIsValid(t *testing.T) {
	if !validLegacyProtocol(builtinLegacyProtocol) {
		t.Fatalf("builtinLegacyProtocol is invalid: %+v", builtinLegacyProtocol)
	}
}

func TestHuangdouMirrorCandidatesAndAliases(t *testing.T) {
	got := huangdouHostCandidates("https://ferncider.cc/")
	if got[0] != "https://ferncider.cc" {
		t.Fatalf("preferred host not first: %v", got)
	}
	if len(got) != len(huangdouMirrorHosts) {
		t.Fatalf("candidate count = %d, want %d", len(got), len(huangdouMirrorHosts))
	}
	if len(got) != 10 {
		t.Fatalf("mirror count = %d, want 10", len(got))
	}
	for _, host := range huangdouMirrorHosts {
		hostname := strings.TrimPrefix(host, "https://")
		if !isHuangdouHost(hostname) {
			t.Fatalf("isHuangdouHost(%q) = false", hostname)
		}
		if canonicalProviderSource(hostname) != sourceHuangdou {
			t.Fatalf("canonicalProviderSource(%q) = %q", hostname, canonicalProviderSource(hostname))
		}
	}
	for _, host := range []string{"languodrama.com", "www.languodrama.com", "languo.ai"} {
		if canonicalProviderSource(host) != sourceLanguo {
			t.Fatalf("canonicalProviderSource(%q) = %q", host, canonicalProviderSource(host))
		}
	}
}
