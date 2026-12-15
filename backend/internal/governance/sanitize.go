package governance

import (
	"errors"
	"strings"
)

var ErrCredentialInPayload = errors.New("credentials, tokens, or API keys must not be included in governance requests or metadata")

var forbiddenSecretMarkers = []string{
	"bearer ",
	"sk-",
	"sk_live_",
	"sk_test_",
	"ghp_",
	"gho_",
	"ghs_",
	"github_pat_",
	"xoxb-",
	"xoxp-",
	"xoxa-",
	"aiza",
	"akia",
	"eyj",
	"-----begin ",
	"api_key=",
	"apikey=",
	"access_token=",
	"client_secret=",
	"password=",
}

// ContainsCredentialLikeText detects API keys, bearer tokens, JWTs, PEM blocks, or inline secrets.
func ContainsCredentialLikeText(text string) bool {
	trimmed := strings.TrimSpace(text)
	if trimmed == "" {
		return false
	}
	lower := strings.ToLower(trimmed)
	for _, marker := range forbiddenSecretMarkers {
		if strings.Contains(lower, marker) {
			return true
		}
	}
	return false
}

// RejectCredentials validates that none of the provided user-supplied strings contain credential material.
func RejectCredentials(values ...string) error {
	for _, v := range values {
		if ContainsCredentialLikeText(v) {
			return ErrCredentialInPayload
		}
	}
	return nil
}
