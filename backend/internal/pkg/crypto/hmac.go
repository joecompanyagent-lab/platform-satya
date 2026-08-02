package crypto

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// GenerateTicketHMAC generates a deterministic 64-character HMAC-SHA256 signature for a ticket
func GenerateTicketHMAC(ticketID, eventID, attendeeID string, secretKey []byte) string {
	payload := fmt.Sprintf("SATYA:%s:%s:%s", eventID, ticketID, attendeeID)
	return GenerateHMACSignature(payload, string(secretKey))
}

// VerifyTicketHMAC verifies whether a raw HMAC string matches expected ticket payload
func VerifyTicketHMAC(ticketCode, ticketID, eventID, attendeeID string, secretKey []byte) bool {
	expectedHMAC := GenerateTicketHMAC(ticketID, eventID, attendeeID, secretKey)
	return strings.EqualFold(ticketCode, expectedHMAC)
}

// GenerateHMACSignature generates a generic HMAC-SHA256 signature for any payload string
func GenerateHMACSignature(payload string, secretKey string) string {
	mac := hmac.New(sha256.New, []byte(secretKey))
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}
