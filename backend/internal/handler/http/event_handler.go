package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/satya-platform/satya-backend/internal/pkg/response"
	"github.com/satya-platform/satya-backend/internal/usecase"
)

type EventHandler struct {
	eventUC *usecase.EventUseCase
}

func NewEventHandler(eventUC *usecase.EventUseCase) *EventHandler {
	return &EventHandler{eventUC: eventUC}
}

func (h *EventHandler) CreateEvent(c *gin.Context) {
	var input usecase.CreateEventInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.JSONError(c, http.StatusBadRequest, "ERR_INVALID_PAYLOAD", err.Error(), nil)
		return
	}

	event, err := h.eventUC.CreateEvent(input)
	if err != nil {
		response.JSONError(c, http.StatusInternalServerError, "ERR_CREATE_EVENT_FAILED", err.Error(), nil)
		return
	}

	response.JSONSuccess(c, http.StatusCreated, "EVENT_CREATED", "Event berhasil terbuat", event)
}

func (h *EventHandler) ListEvents(c *gin.Context) {
	events, err := h.eventUC.ListEvents()
	if err != nil {
		response.JSONError(c, http.StatusInternalServerError, "ERR_LIST_EVENTS_FAILED", err.Error(), nil)
		return
	}

	response.JSONSuccess(c, http.StatusOK, "EVENTS_RETRIEVED", "Daftar event berhasil diambil", events)
}

func (h *EventHandler) AddTier(c *gin.Context) {
	eventIDParam := c.Param("id")
	eventID, err := uuid.Parse(eventIDParam)
	if err != nil {
		response.JSONError(c, http.StatusBadRequest, "ERR_INVALID_EVENT_ID", "ID Event tidak valid", nil)
		return
	}

	var input usecase.CreateTierInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.JSONError(c, http.StatusBadRequest, "ERR_INVALID_PAYLOAD", err.Error(), nil)
		return
	}

	tier, err := h.eventUC.AddTicketTier(eventID, input)
	if err != nil {
		response.JSONError(c, http.StatusBadRequest, "ERR_ADD_TIER_FAILED", err.Error(), nil)
		return
	}

	response.JSONSuccess(c, http.StatusCreated, "TIER_ADDED", "Tier tiket berhasil ditambahkan", tier)
}

func (h *EventHandler) RegisterTicket(c *gin.Context) {
	var input usecase.RegisterTicketInput
	if err := c.ShouldBindJSON(&input); err != nil {
		response.JSONError(c, http.StatusBadRequest, "ERR_INVALID_PAYLOAD", err.Error(), nil)
		return
	}

	ticket, err := h.eventUC.RegisterAttendeeTicket(input)
	if err != nil {
		response.JSONError(c, http.StatusBadRequest, "ERR_REGISTRATION_FAILED", err.Error(), nil)
		return
	}

	response.JSONSuccess(c, http.StatusCreated, "TICKET_ISSUED", "Pendaftaran berhasil, E-Ticket terbit", ticket)
}
