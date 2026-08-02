package usecase_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/satya-platform/satya-backend/internal/domain"
	"github.com/satya-platform/satya-backend/internal/pkg/crypto"
	"github.com/satya-platform/satya-backend/internal/usecase"
)

// Mock Repositories
type mockTicketRepo struct {
	tickets   map[string]*domain.Ticket
	attendees map[string]*domain.Attendee
}

func (m *mockTicketRepo) CreateAttendee(attendee *domain.Attendee) error {
	if m.attendees == nil {
		m.attendees = make(map[string]*domain.Attendee)
	}
	m.attendees[attendee.Email] = attendee
	return nil
}

func (m *mockTicketRepo) FindAttendeeByEmail(email string) (*domain.Attendee, error) {
	if a, ok := m.attendees[email]; ok {
		return a, nil
	}
	return nil, errors.New("attendee not found")
}

func (m *mockTicketRepo) CreateTicket(ticket *domain.Ticket) error {
	if m.tickets == nil {
		m.tickets = make(map[string]*domain.Ticket)
	}
	m.tickets[ticket.TicketCode] = ticket
	return nil
}

func (m *mockTicketRepo) FindByTicketCode(code string) (*domain.Ticket, error) {
	if t, ok := m.tickets[code]; ok {
		return t, nil
	}
	return nil, errors.New("ticket not found")
}

func (m *mockTicketRepo) UpdateTicketStatus(ticketID uuid.UUID, status string, checkedInAt time.Time) error {
	for _, t := range m.tickets {
		if t.TicketID == ticketID {
			t.Status = status
			t.CheckedInAt = &checkedInAt
			return nil
		}
	}
	return errors.New("ticket not found")
}

type mockCheckinRepo struct {
	logs []*domain.CheckinLog
}

func (m *mockCheckinRepo) CreateLog(log *domain.CheckinLog) error {
	m.logs = append(m.logs, log)
	return nil
}

func (m *mockCheckinRepo) GetOccupancyCount(eventID uuid.UUID) (int64, error) {
	return int64(len(m.logs)), nil
}

func TestVerifyAndCheckinTicket_Success(t *testing.T) {
	hmacSecret := "satya_hmac_secret_key_2026"
	ticketID := uuid.New()
	eventID := uuid.New()
	attendeeID := uuid.New()
	scannedBy := uuid.New()

	validCode := crypto.GenerateTicketHMAC(ticketID.String(), eventID.String(), attendeeID.String(), []byte(hmacSecret))

	ticket := &domain.Ticket{
		TicketID:   ticketID,
		EventID:    eventID,
		AttendeeID: attendeeID,
		TicketCode: validCode,
		Status:     "ISSUED",
		Attendee: &domain.Attendee{
			FullName: "Budi Santoso",
		},
		Event: &domain.Event{
			Title: "Festival Desa Satya 2026",
		},
	}

	ticketRepo := &mockTicketRepo{tickets: map[string]*domain.Ticket{validCode: ticket}}
	checkinRepo := &mockCheckinRepo{logs: []*domain.CheckinLog{}}

	scanUC := usecase.NewScanUseCase(ticketRepo, checkinRepo, hmacSecret)

	input := usecase.VerifyScanInput{
		TicketCode:   validCode,
		ScannedBy:    scannedBy,
		GateLocation: "Gate Utara 01",
		DeviceID:     "SCANNER-DEV-001",
	}

	res, err := scanUC.VerifyAndCheckinTicket(input)
	if err != nil {
		t.Fatalf("Expected checkin to succeed, got error: %v", err)
	}

	if res.Status != "CHECKED_IN" {
		t.Errorf("Expected status to be CHECKED_IN, got %s", res.Status)
	}

	if res.AttendeeName != "Budi Santoso" {
		t.Errorf("Expected attendee name 'Budi Santoso', got '%s'", res.AttendeeName)
	}

	if len(checkinRepo.logs) != 1 {
		t.Errorf("Expected 1 checkin log entry, got %d", len(checkinRepo.logs))
	}
}

func TestVerifyAndCheckinTicket_AntiPassbackDuplicateScan(t *testing.T) {
	hmacSecret := "satya_hmac_secret_key_2026"
	ticketID := uuid.New()
	eventID := uuid.New()
	attendeeID := uuid.New()
	scannedBy := uuid.New()

	validCode := crypto.GenerateTicketHMAC(ticketID.String(), eventID.String(), attendeeID.String(), []byte(hmacSecret))

	ticket := &domain.Ticket{
		TicketID:   ticketID,
		EventID:    eventID,
		AttendeeID: attendeeID,
		TicketCode: validCode,
		Status:     "CHECKED_IN", // Already scanned!
	}

	ticketRepo := &mockTicketRepo{tickets: map[string]*domain.Ticket{validCode: ticket}}
	checkinRepo := &mockCheckinRepo{logs: []*domain.CheckinLog{}}

	scanUC := usecase.NewScanUseCase(ticketRepo, checkinRepo, hmacSecret)

	input := usecase.VerifyScanInput{
		TicketCode:   validCode,
		ScannedBy:    scannedBy,
		GateLocation: "Gate Utara 01",
		DeviceID:     "SCANNER-DEV-001",
	}

	_, err := scanUC.VerifyAndCheckinTicket(input)
	if err == nil {
		t.Fatalf("Expected anti-passback error for duplicate scan, got nil")
	}
}
