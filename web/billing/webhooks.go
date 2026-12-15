package billing

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"
)

// ErrBadSignature means a webhook didn't come from Stripe, or came too late.
var ErrBadSignature = errors.New("billing: invalid Stripe-Signature")

// Tolerance is how old a signed webhook may be, as in Stripe's own libraries.
const Tolerance = 5 * time.Minute

// TrackedEvents are the events that can change a subscription. Each one only
// tells us which customer to Sync.
var TrackedEvents = []string{
	"checkout.session.completed",
	"customer.subscription.created",
	"customer.subscription.updated",
	"customer.subscription.deleted",
	"customer.subscription.paused",
	"customer.subscription.resumed",
	"customer.subscription.pending_update_applied",
	"customer.subscription.pending_update_expired",
	"customer.subscription.trial_will_end",
	"invoice.paid",
	"invoice.payment_failed",
	"invoice.payment_action_required",
	"invoice.upcoming",
	"invoice.marked_uncollectible",
	"invoice.payment_succeeded",
	"payment_intent.succeeded",
	"payment_intent.payment_failed",
	"payment_intent.canceled",
}

// Verify checks a webhook's Stripe-Signature header against the endpoint
// secret: an HMAC-SHA256 of "timestamp.payload".
func Verify(payload []byte, header, secret string, now time.Time) error {
	if secret == "" || header == "" {
		return ErrBadSignature
	}

	var timestamp string
	var signatures []string
	for part := range strings.SplitSeq(header, ",") {
		key, value, _ := strings.Cut(strings.TrimSpace(part), "=")
		switch key {
		case "t":
			timestamp = value
		case "v1":
			signatures = append(signatures, value)
		}
	}

	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil || now.Sub(time.Unix(seconds, 0)).Abs() > Tolerance {
		return ErrBadSignature
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "."))
	mac.Write(payload)
	expected := mac.Sum(nil)
	for _, signature := range signatures {
		if got, err := hex.DecodeString(signature); err == nil && hmac.Equal(got, expected) {
			return nil
		}
	}

	return ErrBadSignature
}

// Sign returns a Stripe-Signature header for the payload, for tests and the
// Stripe CLI's forwarding in development.
func Sign(payload []byte, secret string, at time.Time) string {
	timestamp := strconv.FormatInt(at.Unix(), 10)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + "."))
	mac.Write(payload)

	return "t=" + timestamp + ",v1=" + hex.EncodeToString(mac.Sum(nil))
}

// CustomerOf returns the customer a tracked event is about, or "" when the
// event isn't one that changes a subscription.
func CustomerOf(payload []byte) (string, error) {
	var event struct {
		Type string `json:"type"`
		Data struct {
			Object struct {
				Customer json.RawMessage `json:"customer"`
			} `json:"object"`
		} `json:"data"`
	}
	if err := json.Unmarshal(payload, &event); err != nil {
		return "", err
	}
	if !slices.Contains(TrackedEvents, event.Type) {
		return "", nil
	}

	var customer string
	if err := json.Unmarshal(event.Data.Object.Customer, &customer); err != nil || customer == "" {
		return "", errors.New("billing: " + event.Type + " has no customer ID")
	}

	return customer, nil
}
