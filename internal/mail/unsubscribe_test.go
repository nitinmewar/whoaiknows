package mail

import (
	"strings"
	"testing"
)

func TestUnsubscribeTokenIsBoundToTheAddressAndTheSalt(t *testing.T) {
	u := UnsubscribeURL("https://who.example", "salt", "a+b@x.co")
	if !strings.HasPrefix(u, "https://who.example/unsubscribe?e=a%2Bb%40x.co&t=") {
		t.Fatalf("url: %s", u)
	}
	tok := UnsubscribeToken("salt", "a+b@x.co")
	if !ValidUnsubscribe("salt", "a+b@x.co", tok) {
		t.Fatal("the right token must validate")
	}
	if ValidUnsubscribe("salt", "other@x.co", tok) || ValidUnsubscribe("other", "a+b@x.co", tok) || ValidUnsubscribe("salt", "a+b@x.co", "") {
		t.Fatal("a token for one address under one salt must not open another")
	}
}
