package stripe

import (
	"errors"
	"strings"

	stripewebhook "github.com/stripe/stripe-go/v79/webhook"
)

var ErrMissingSignature = errors.New("missing stripe signature header")

type Verifier struct {
	secret string
	strict bool
}

func NewVerifier(secret string, strict bool) Verifier {
	return Verifier{secret: strings.TrimSpace(secret), strict: strict}
}

func (v Verifier) Verify(payload []byte, signature string) error {
	if v.secret == "" {
		if v.strict {
			return ErrMissingSignature
		}
		return nil
	}

	if strings.TrimSpace(signature) == "" {
		return ErrMissingSignature
	}

	_, err := stripewebhook.ConstructEvent(payload, signature, v.secret)
	return err
}
