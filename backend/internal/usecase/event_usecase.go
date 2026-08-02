package usecase

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/satya-platform/satya-backend/internal/domain"
	"github.com/satya-platform/satya-backend/internal/pkg/crypto"
)

type EventUseCase struct {
	eventRepo  domain.EventRepository
	ticketRepo domain.TicketRepository
	hmacSecret string
}

func NewEventUseCase(eventRepo domain.EventRepository, ticketRepo domain.TicketRepository, hmacSecret string) *EventUseCase {
	return &EventUseCase{
		eventRepo:  eventRepo,
		ticketRepo: ticketRepo,
		hmacSecret: hmacSecret,
	}
}

type CreateEventInput struct {
	Title         string    `json:"title" binding:"required"`
	Description   string    `json:"description"`
	VenueName     string    `json:"venue_name" binding:"required"`
	VenueCapacity int       `json:"venue_capacity" binding:"required,gt=0"`
	StartTime     time.Time `json:"start_time" binding:"required"`
	EndTime       time.Time `json:"end_time" binding:"required"`
}

type CreateTierInput struct {
	TierName   string  `json:"tier_name" binding:"required"`
	Price      float64 `json:"price" binding:"gte=0"`
	TotalQuota int     `json:"total_quota" binding:"required,gt=0"`
}

type RegisterTicketInput struct {
	EventID     uuid.UUID `json:"event_id" binding:"required"`
	TierID      uuid.UUID `json:"tier_id" binding:"required"`
	FullName    string    `json:"full_name" binding:"required"`
	Email       string    `json:"email" binding:"required,email"`
	PhoneNumber string    `json:"phone_number" binding:"required"`
}

func (u *EventUseCase) CreateEvent(input CreateEventInput) (*domain.Event, error) {
	event := &domain.Event{
		EventID:       uuid.New(),
		Title:         input.Title,
		Description:   input.Description,
		VenueName:     input.VenueName,
		VenueCapacity: input.VenueCapacity,
		StartTime:     input.StartTime,
		EndTime:       input.EndTime,
		Status:        "PUBLISHED",
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	if err := u.eventRepo.CreateEvent(event); err != nil {
		return nil, err
	}
	return event, nil
}

func (u *EventUseCase) AddTicketTier(eventID uuid.UUID, input CreateTierInput) (*domain.TicketTier, error) {
	_, err := u.eventRepo.FindEventByID(eventID)
	if err != nil {
		return nil, errors.New("event not found")
	}

	tier := &domain.TicketTier{
		TierID:         uuid.New(),
		EventID:        eventID,
		TierName:       input.TierName,
		Price:          input.Price,
		TotalQuota:     input.TotalQuota,
		AvailableQuota: input.TotalQuota,
		CreatedAt:      time.Now(),
	}

	if err := u.eventRepo.CreateTicketTier(tier); err != nil {
		return nil, err
	}
	return tier, nil
}

func (u *EventUseCase) ListEvents() ([]domain.Event, error) {
	return u.eventRepo.ListEvents()
}

func (u *EventUseCase) RegisterAttendeeTicket(input RegisterTicketInput) (*domain.Ticket, error) {
	// 1. Check tier availability
	tier, err := u.eventRepo.FindTierByID(input.TierID)
	if err != nil {
		return nil, errors.New("ticket tier not found")
	}
	if tier.AvailableQuota <= 0 {
		return nil, errors.New("ticket tier quota exhausted")
	}

	// 2. Find or Create Attendee
	attendee, err := u.ticketRepo.FindAttendeeByEmail(input.Email)
	if err != nil {
		attendee = &domain.Attendee{
			AttendeeID:  uuid.New(),
			FullName:    input.FullName,
			Email:       input.Email,
			PhoneNumber: input.PhoneNumber,
			CreatedAt:   time.Now(),
		}
		if err := u.ticketRepo.CreateAttendee(attendee); err != nil {
			return nil, err
		}
	}

	// 3. Generate Ticket & HMAC Code
	ticketID := uuid.New()
	ticketCode := crypto.GenerateTicketHMAC(ticketID.String(), input.EventID.String(), attendee.AttendeeID.String(), []byte(u.hmacSecret))

	ticket := &domain.Ticket{
		TicketID:   ticketID,
		EventID:    input.EventID,
		TierID:     input.TierID,
		AttendeeID: attendee.AttendeeID,
		TicketCode: ticketCode,
		Status:     "ISSUED",
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
		Tier:       tier,
		Attendee:   attendee,
	}

	if err := u.ticketRepo.CreateTicket(ticket); err != nil {
		return nil, err
	}

	return ticket, nil
}
