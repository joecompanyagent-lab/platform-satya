package crypto_test

import (
	"testing"

	"github.com/satya-platform/satya-backend/internal/pkg/crypto"
)

func TestHMACGenerationAndVerification(t *testing.T) {
	ticketID := "e90f23b2-9d3d-4c33-875f-2b1029c71a01"
	eventID := "b1234567-89ab-cdef-0123-456789abcdef"
	attendeeID := "c7654321-89ab-cdef-0123-456789abcdef"
	secretKey := []byte("satya_hmac_secret_key_2026")

	// 1. Generate HMAC Signature
	signature := crypto.GenerateTicketHMAC(ticketID, eventID, attendeeID, secretKey)
	if len(signature) != 64 {
		t.Fatalf("Expected HMAC hex string length to be 64, got %d", len(signature))
	}

	// 2. Verify Valid HMAC
	isValid := crypto.VerifyTicketHMAC(signature, ticketID, eventID, attendeeID, secretKey)
	if !isValid {
		t.Errorf("Expected HMAC verification to succeed for valid signature")
	}

	// 3. Verify Invalid HMAC Code
	isTamperedValid := crypto.VerifyTicketHMAC("invalid_hmac_code_123456789012345678901234567890123456789012345678", ticketID, eventID, attendeeID, secretKey)
	if isTamperedValid {
		t.Errorf("Expected HMAC verification to fail for tampered code")
	}

	// 4. Verify Invalid Secret Key
	isWrongKeyValid := crypto.VerifyTicketHMAC(signature, ticketID, eventID, attendeeID, []byte("wrong_secret_key"))
	if isWrongKeyValid {
		t.Errorf("Expected HMAC verification to fail for wrong secret key")
	}
}
