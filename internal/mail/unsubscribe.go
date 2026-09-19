package mail

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"net/url"
)

// UnsubscribeToken is an HMAC of the address under the server's salt, so a
// link can opt out only the address it was made for and nobody can forge
// one for somebody else.
func UnsubscribeToken(salt, email string) string {
	m := hmac.New(sha256.New, []byte(salt))
	m.Write([]byte(email))
	return base64.RawURLEncoding.EncodeToString(m.Sum(nil))
}

// UnsubscribeURL is the link every lead mail ends with.
func UnsubscribeURL(base, salt, email string) string {
	return base + "/unsubscribe?e=" + url.QueryEscape(email) + "&t=" + UnsubscribeToken(salt, email)
}

// ValidUnsubscribe checks a token in constant time.
func ValidUnsubscribe(salt, email, token string) bool {
	return hmac.Equal([]byte(UnsubscribeToken(salt, email)), []byte(token))
}
