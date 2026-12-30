package didit

// import (
// 	"crypto/hmac"
// 	"crypto/sha256"
// 	"crypto/subtle"
// 	"encoding/hex"
// 	"encoding/json"
// 	"errors"
// 	"fmt"
// 	"math"
// 	"time"
// )

// // VerifyWebhookSignature verifies the authenticity of a Didit webhook request.
// // It checks timestamp freshness (anti-replay) and validates HMAC-SHA256 signature using constant-time comparison.
// func (c *Client) VerifyWebhookSignature(rawBody []byte, signature string, timestamp int64) error {
// 	if c.webhookSecret == "" {
// 		return errors.New("didit webhook secret is not configured")
// 	}
// 	if signature == "" {
// 		return errors.New("missing webhook signature")
// 	}

// 	// Validate timestamp freshness
// 	if timestamp > 0 {
// 		now := time.Now().Unix()
// 		diff := math.Abs(float64(now - timestamp))
// 		if diff > c.webhookTolerance.Seconds() {
// 			return fmt.Errorf("webhook timestamp outside tolerance window (diff: %.0fs)", diff)
// 		}
// 	}

// 	// Compute expected HMAC-SHA256 signature
// 	mac := hmac.New(sha256.New, []byte(c.webhookSecret))
// 	mac.Write(rawBody)
// 	expectedSignature := hex.EncodeToString(mac.Sum(nil))

// 	if subtle.ConstantTimeCompare([]byte(expectedSignature), []byte(signature)) != 1 {
// 		return errors.New("invalid webhook signature")
// 	}

// 	return nil
// }

// // ParseWebhook verifies and decodes a Didit webhook notification.
// func (c *Client) ParseWebhook(rawBody []byte, signature string, timestamp int64) (*WebhookEvent, error) {
// 	if err := c.VerifyWebhookSignature(rawBody, signature, timestamp); err != nil {
// 		return nil, err
// 	}

// 	var event WebhookEvent
// 	if err := json.Unmarshal(rawBody, &event); err != nil {
// 		return nil, fmt.Errorf("decode didit webhook payload: %w", err)
// 	}

// 	return &event, nil
// }
