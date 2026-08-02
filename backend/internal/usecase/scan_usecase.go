package usecase

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/satya-platform/satya-backend/internal/domain"
	"github.com/satya-platform/satya-backend/internal/pkg/crypto"
)

type ScanUseCase struct {
	ticketRepo  domain.TicketRepository
	checkinRepo domain.CheckinRepository
	hmacSecret  string
}

func NewScanUseCase(ticketRepo domain.TicketRepository, checkinRepo domain.CheckinRepository, hmacSecret string) *ScanUseCase {
	return &ScanUseCase{
		ticketRepo:  ticketRepo,
		checkinRepo: checkinRepo,
		hmacSecret:  hmacSecret,
	}
}

type VerifyScanInput struct {
	TicketCode    string    `json:"ticket_code" binding:"required"`
	ScannedBy     uuid.UUID `json:"scanned_by" binding:"required"`
	GateLocation  string    `json:"gate_location" binding:"required"`
	DeviceID      string    `json:"device_id" binding:"required"`
	IsOfflineSync bool      `json:"is_offline_sync"`
}

type ScanVerificationResult struct {
	TicketID     uuid.UUID `json:"ticket_id"`
	TicketCode   string    `json:"ticket_code"`
	AttendeeName string    `json:"attendee_name"`
	TierName     string    `json:"tier_name"`
	EventTitle   string    `json:"event_title"`
	Status       string    `json:"status"`
	CheckedInAt  time.Time `json:"checked_in_at"`
	GateLocation string    `json:"gate_location"`
}

func (u *ScanUseCase) VerifyAndCheckinTicket(input VerifyScanInput) (*ScanVerificationResult, error) {
	// 1. Fetch ticket from DB
	ticket, err := u.ticketRepo.FindByTicketCode(input.TicketCode)
	if err != nil {
		return nil, errors.New("ERR_TICKET_NOT_FOUND: Kode tiket tidak terdaftar dalam sistem")
	}

	// 2. Cryptographic HMAC Signature Verification
	if !crypto.VerifyTicketHMAC(input.TicketCode, ticket.TicketID.String(), ticket.EventID.String(), ticket.AttendeeID.String(), []byte(u.hmacSecret)) {
		return nil, errors.New("ERR_INVALID_HMAC: Tanda tangan enkripsi QR Tiket tidak sah / terindikasi fiktif")
	}

	// 3. Anti-passback check: duplicate scan verification
	if ticket.Status == "CHECKED_IN" {
		return nil, errors.New("ERR_TICKET_ALREADY_USED: Tiket telah di-scan sebelumnya pada gate masuk")
	}

	if ticket.Status == "CANCELLED" || ticket.Status == "EXPIRED" {
		return nil, errors.New("ERR_TICKET_INVALID_STATUS: Tiket sudah tidak aktif / dibatalkan")
	}

	// 4. Update ticket status to CHECKED_IN
	now := time.Now()
	if err := u.ticketRepo.UpdateTicketStatus(ticket.TicketID, "CHECKED_IN", now); err != nil {
		return nil, err
	}

	// 5. Create Checkin Log Record
	log := &domain.CheckinLog{
		LogID:         uuid.New(),
		TicketID:      ticket.TicketID,
		ScannedBy:     input.ScannedBy,
		ScannedAt:     now,
		GateLocation:  input.GateLocation,
		DeviceID:      input.DeviceID,
		IsOfflineSync: input.IsOfflineSync,
	}
	if err := u.checkinRepo.CreateLog(log); err != nil {
		return nil, err
	}

	attendeeName := ""
	if ticket.Attendee != nil {
		attendeeName = ticket.Attendee.FullName
	}

	tierName := ""
	if ticket.Tier != nil {
		tierName = ticket.Tier.TierName
	}

	eventTitle := ""
	if ticket.Event != nil {
		eventTitle = ticket.Event.Title
	}

	return &ScanVerificationResult{
		TicketID:     ticket.TicketID,
		TicketCode:   ticket.TicketCode,
		AttendeeName: attendeeName,
		TierName:     tierName,
		EventTitle:   eventTitle,
		Status:       "CHECKED_IN",
		CheckedInAt:  now,
		GateLocation: input.GateLocation,
	}, nil
}
