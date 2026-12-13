package service

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"sort"
	"strconv"
	"strings"
	"time"

	"commerce-platform/internal/domain/ticket"
	"commerce-platform/internal/domain/user"
	"commerce-platform/internal/pkg/metrics"
	"commerce-platform/internal/repository"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrCustomerServiceConversationAccessDenied   = errors.New("conversation access denied")
	ErrCustomerServiceOwnerRequired              = errors.New("conversation owner is required")
	ErrCustomerServiceAgentAccessDenied          = errors.New("agent conversation access denied")
	ErrCustomerServiceInvalidStatus              = errors.New("invalid customer-service conversation status")
	ErrCustomerServiceInvalidStatusTransition    = errors.New("invalid customer-service conversation status transition")
	ErrCustomerServiceStatusVersionRequired      = errors.New("expected status version is required")
	ErrCustomerServiceMessageIdempotencyConflict = errors.New("customer-service client message ID was reused with different content")
	ErrCustomerServiceInvalidReadCursor          = errors.New("customer-service read cursor is not a visible agent message in this conversation")
	ErrCustomerServiceStatusReasonTooLong        = errors.New("customer-service status reason is too long")
	ErrCustomerServiceBulkArchiveLimitExceeded   = errors.New("customer-service bulk archive is limited to 100 conversations")
)

const (
	customerServiceStatusReasonManualChange      = "manual_status_change"
	customerServiceStatusReasonSameOwnerTransfer = "same_owner_transfer"
	customerServiceStatusReasonCustomerMessage   = "customer_message"
	customerServiceStatusReasonOperatorReopen    = "operator_reopen"
	customerServiceStatusReasonOperatorResolve   = "operator_resolve"
	customerServiceStatusReasonCloseAndArchive   = "operator_close_and_archive"
)

type CustomerServiceOwner struct {
	UserID             *uint
	VisitorSessionHash string
}

type CustomerServiceUnreadSummary struct {
	ConversationID    string
	LastReadMessageID uint
	UnreadCount       int
}

type CustomerServiceConversationListInput struct {
	AssignedTo *uint
	GroupID    *uint
	View       string
	Status     string
	UnreadOnly bool
	Identity   string
	Search     string
}

type CustomerServiceConversationStatusInput struct {
	Status                string
	ExpectedStatusVersion uint
	Archive               *bool
	ReasonCode            string
	Reason                string
}

type CustomerServiceBulkArchiveResult struct {
	ArchivedConversationIDs []uint
	Mutation                *CustomerServiceRealtimeMutation
}

// CustomerServiceRealtimeMutation contains the committed realtime
// invalidation(s) for one customer-service command. Event is retained as the
// first-event compatibility field; handlers should publish RealtimeEvents so
// compound commands fan out every durable invalidation.
type CustomerServiceRealtimeMutation struct {
	Event  CustomerServiceRealtimeEvent
	Events []CustomerServiceRealtimeEvent
}

type CustomerServiceMessageCursor struct {
	CreatedAt time.Time
	ID        uint
}

type CustomerServiceMessageCursorPage struct {
	Messages []ticket.TicketMessage
	Total    int64
	HasMore  bool
	HasOlder bool
	HasNewer bool
}

func newCustomerServiceRealtimeMutation(events ...CustomerServiceRealtimeEvent) *CustomerServiceRealtimeMutation {
	if len(events) == 0 {
		return nil
	}
	return &CustomerServiceRealtimeMutation{
		Event:  events[0],
		Events: append([]CustomerServiceRealtimeEvent(nil), events...),
	}
}

func (m *CustomerServiceRealtimeMutation) RealtimeEvents() []CustomerServiceRealtimeEvent {
	if m == nil {
		return nil
	}
	if len(m.Events) > 0 {
		return append([]CustomerServiceRealtimeEvent(nil), m.Events...)
	}
	if strings.TrimSpace(m.Event.EventID) == "" {
		return nil
	}
	return []CustomerServiceRealtimeEvent{m.Event}
}

func (s *TicketService) GetCustomerServiceConversations(page, pageSize int) ([]ticket.Ticket, int64, error) {
	return s.ListCustomerServiceConversationsForAgent(page, pageSize, 0, true, CustomerServiceConversationListInput{})
}

func (s *TicketService) GetCustomerServiceConversationsForAgent(page, pageSize int, agentUserID uint, canViewAll bool) ([]ticket.Ticket, int64, error) {
	return s.ListCustomerServiceConversationsForAgent(page, pageSize, agentUserID, canViewAll, CustomerServiceConversationListInput{})
}

func (s *TicketService) ListCustomerServiceConversationsForAgent(page, pageSize int, agentUserID uint, canViewAll bool, input CustomerServiceConversationListInput) ([]ticket.Ticket, int64, error) {
	filters := repository.CustomerServiceConversationFilters{
		AssignedTo:      input.AssignedTo,
		GroupID:         input.GroupID,
		RecipientUserID: agentUserID,
		View:            input.View,
		Status:          input.Status,
		UnreadOnly:      input.UnreadOnly,
		Identity:        input.Identity,
		Search:          input.Search,
	}

	if !canViewAll {
		if agentUserID == 0 {
			return nil, 0, ErrCustomerServiceAgentAccessDenied
		}
		filters.AssignedTo = &agentUserID
	}

	return s.ticketRepo.FindCustomerServiceConversations(page, pageSize, filters)
}

func (s *TicketService) ListCustomerServiceConversationsInWindowForAgent(start, end time.Time, agentUserID uint, canViewAll bool) ([]ticket.Ticket, error) {
	filters := repository.CustomerServiceConversationFilters{}
	if !canViewAll {
		if agentUserID == 0 {
			return nil, ErrCustomerServiceAgentAccessDenied
		}
		filters.AssignedTo = &agentUserID
	}
	return s.ticketRepo.FindCustomerServiceConversationsInWindow(start, end, filters)
}

func (s *TicketService) GetCustomerServiceMessagesForAgent(ticketID uint, agentUserID uint, canViewAll bool, limit, offset int) ([]ticket.TicketMessage, error) {
	if _, err := s.getAgentAccessibleCustomerServiceConversation(ticketID, agentUserID, canViewAll); err != nil {
		return nil, err
	}
	return s.ticketRepo.FindMessagesByTicketID(ticketID, limit, offset)
}

func (s *TicketService) GetCustomerServiceMessagesForAgentPage(ticketID uint, agentUserID uint, canViewAll bool, limit, offset int) ([]ticket.TicketMessage, int64, error) {
	if _, err := s.getAgentAccessibleCustomerServiceConversation(ticketID, agentUserID, canViewAll); err != nil {
		return nil, 0, err
	}
	total, err := s.ticketRepo.CountMessagesByTicketID(ticketID)
	if err != nil {
		return nil, 0, err
	}
	messages, err := s.ticketRepo.FindMessagesByTicketID(ticketID, limit, offset)
	return messages, total, err
}

func (s *TicketService) GetCustomerServiceConversationForAgent(ticketID uint, agentUserID uint, canViewAll bool) (*ticket.Ticket, error) {
	return s.getAgentAccessibleCustomerServiceConversation(ticketID, agentUserID, canViewAll)
}

func (s *TicketService) AddCustomerServiceAgentMessage(m *ticket.TicketMessage, agentUserID uint, canViewAll bool) error {
	if m == nil {
		return errors.New("message is required")
	}
	t, err := s.getAgentAccessibleCustomerServiceConversation(m.TicketID, agentUserID, canViewAll)
	if err != nil {
		return err
	}

	m.UserID = &agentUserID
	m.IsStaff = true
	m.MessageType = normalizeCustomerServiceMessageType(m.MessageType)
	actorUserID := agentUserID
	return s.persistCustomerServiceMessage(t, m, CustomerServiceRealtimeActor{Kind: "agent", UserID: &actorUserID}, canViewAll)
}

func (s *TicketService) MarkCustomerServiceMessagesReadForAgent(ticketID uint, agentUserID uint, canViewAll bool) error {
	_, err := s.MarkCustomerServiceMessagesReadForAgentWithRealtimeEvent(ticketID, agentUserID, canViewAll)
	return err
}

func (s *TicketService) MarkCustomerServiceMessagesReadForAgentWithRealtimeEvent(ticketID uint, agentUserID uint, canViewAll bool) (*CustomerServiceRealtimeMutation, error) {
	if agentUserID == 0 {
		return nil, ErrCustomerServiceAgentAccessDenied
	}
	var mutation *CustomerServiceRealtimeMutation
	err := s.ticketRepo.WithinTx(func(ticketRepo *repository.TicketRepository, tx *gorm.DB) error {
		conversation, err := ticketRepo.FindTicketByIDForUpdate(ticketID)
		if err != nil {
			return err
		}
		if err := validateAgentCustomerServiceConversation(conversation, agentUserID, canViewAll); err != nil {
			return err
		}

		readAt := time.Now().UTC()
		state, changed, err := ticketRepo.AdvanceCustomerServiceInboxRead(ticketID, agentUserID, readAt)
		if err != nil {
			return err
		}
		if !changed {
			return nil
		}
		if s.customerServiceRealtimeOutbox == nil {
			return errors.New("customer-service realtime outbox is unavailable")
		}

		event := CustomerServiceRealtimeEvent{
			Type:           CustomerServiceEventMessagesRead,
			EventID:        CustomerServiceMessagesReadEventID(ticketID, agentUserID, state.AssignmentVersion, state.LastReadMessageID),
			Audience:       CustomerServiceRealtimeAudienceBackoffice,
			TicketID:       ticketID,
			ConversationID: ticketConversationID(conversation),
			OccurredAt:     readAt,
			Actor:          CustomerServiceRealtimeActor{Kind: "agent", UserID: &agentUserID},
			Payload: map[string]interface{}{
				"reader_kind":          "agent",
				"read_by_user_id":      agentUserID,
				"assignment_version":   state.AssignmentVersion,
				"last_read_message_id": state.LastReadMessageID,
				"read_at":              state.LastReadAt,
			},
		}
		if err := enqueueCustomerServiceRealtimeOutboxEvent(s.customerServiceRealtimeOutbox.WithTx(tx), conversation, event); err != nil {
			return err
		}
		mutation = &CustomerServiceRealtimeMutation{Event: event}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return mutation, nil
}

func (s *TicketService) MarkPublicCustomerServiceMessagesRead(
	conversationID string,
	owner CustomerServiceOwner,
	cursorMessageID uint,
) (CustomerServiceUnreadSummary, *CustomerServiceRealtimeMutation, error) {
	accessibleConversation, err := s.getAccessibleCustomerServiceConversation(conversationID, owner)
	if err != nil {
		return CustomerServiceUnreadSummary{}, nil, err
	}

	owner = normalizeCustomerServiceOwner(owner)
	readAt := time.Now().UTC()
	var summary CustomerServiceUnreadSummary
	var mutation *CustomerServiceRealtimeMutation
	err = s.ticketRepo.WithinTx(func(ticketRepo *repository.TicketRepository, tx *gorm.DB) error {
		conversation, findErr := ticketRepo.FindTicketByIDForUpdate(accessibleConversation.ID)
		if findErr != nil {
			return findErr
		}
		if conversation.Category != customerServiceTicketCategory || !customerServiceOwnerMatches(conversation, owner) {
			return ErrCustomerServiceConversationAccessDenied
		}

		lastReadMessageID, changed, unreadCount, advanceErr := ticketRepo.AdvanceCustomerServiceCustomerReadCursor(
			conversation,
			cursorMessageID,
		)
		if errors.Is(advanceErr, gorm.ErrRecordNotFound) {
			return ErrCustomerServiceInvalidReadCursor
		}
		if advanceErr != nil {
			return advanceErr
		}
		summary = CustomerServiceUnreadSummary{
			ConversationID:    ticketConversationID(conversation),
			LastReadMessageID: lastReadMessageID,
			UnreadCount:       unreadCount,
		}
		if !changed {
			return nil
		}
		if s.customerServiceRealtimeOutbox == nil {
			return errors.New("customer-service realtime outbox is unavailable")
		}

		actor := CustomerServiceRealtimeActor{Kind: "customer", UserID: owner.UserID, Anonymous: owner.UserID == nil}
		readEvent := NewCustomerServiceRealtimeEventWithIDAndAudience(
			uuid.NewString(),
			CustomerServiceEventMessagesRead,
			conversation.ID,
			ticketConversationID(conversation),
			actor,
			CustomerServiceRealtimeAudiencePublic,
			CustomerServiceMessagesReadPayload{
				ReaderKind:        "customer",
				LastReadMessageID: strconv.FormatUint(uint64(lastReadMessageID), 10),
				UnreadCount:       unreadCount,
				ReadAt:            readAt,
			},
		)
		readEvent.OccurredAt = readAt
		if enqueueErr := enqueueCustomerServiceRealtimeOutboxEvent(
			s.customerServiceRealtimeOutbox.WithTx(tx),
			conversation,
			readEvent,
		); enqueueErr != nil {
			return enqueueErr
		}
		mutation = &CustomerServiceRealtimeMutation{Event: readEvent}
		return nil
	})
	if err != nil {
		return CustomerServiceUnreadSummary{}, nil, err
	}
	return summary, mutation, nil
}

func (s *TicketService) TransferCustomerServiceConversationForAgent(ticketID uint, fromAgentUserID uint, canViewAll bool, toAgentUserID uint) error {
	_, err := s.TransferCustomerServiceConversationForAgentWithRealtimeEvent(ticketID, fromAgentUserID, canViewAll, toAgentUserID)
	return err
}

func (s *TicketService) TransferCustomerServiceConversationForAgentWithRealtimeEvent(ticketID uint, fromAgentUserID uint, canViewAll bool, toAgentUserID uint) (*CustomerServiceRealtimeMutation, error) {
	if fromAgentUserID == 0 || toAgentUserID == 0 {
		return nil, ErrCustomerServiceAgentAccessDenied
	}
	var mutation *CustomerServiceRealtimeMutation
	err := s.ticketRepo.WithinTx(func(ticketRepo *repository.TicketRepository, tx *gorm.DB) error {
		conversation, err := ticketRepo.FindTicketByIDForUpdate(ticketID)
		if err != nil {
			return err
		}
		if err := validateAgentCustomerServiceConversation(conversation, fromAgentUserID, canViewAll); err != nil {
			return err
		}

		if conversation.AssignedTo == toAgentUserID {
			if conversation.Status == "in_progress" {
				return nil
			}
			if s.customerServiceRealtimeOutbox == nil {
				return errors.New("customer-service realtime outbox is unavailable")
			}

			statusVersion, changed, err := ticketRepo.UpdateTicketStatusForUpdate(conversation, "in_progress")
			if err != nil {
				return err
			}
			if !changed {
				return nil
			}

			changedAt := time.Now().UTC()
			event := CustomerServiceRealtimeEvent{
				Type:           CustomerServiceEventStatusChanged,
				EventID:        CustomerServiceConversationStatusChangedEventID(ticketID, statusVersion),
				Audience:       CustomerServiceRealtimeAudienceBackoffice,
				TicketID:       ticketID,
				ConversationID: ticketConversationID(conversation),
				OccurredAt:     changedAt,
				Actor:          CustomerServiceRealtimeActor{Kind: "agent", UserID: &fromAgentUserID},
				Payload: map[string]interface{}{
					"previous_status": conversation.Status,
					"status":          "in_progress",
					"status_version":  statusVersion,
					"reason_code":     customerServiceStatusReasonSameOwnerTransfer,
				},
			}
			if err := enqueueCustomerServiceRealtimeOutboxEvent(s.customerServiceRealtimeOutbox.WithTx(tx), conversation, event); err != nil {
				return err
			}
			mutation = &CustomerServiceRealtimeMutation{Event: event}
			return nil
		}
		if s.customerServiceRealtimeOutbox == nil {
			return errors.New("customer-service realtime outbox is unavailable")
		}
		if err := ticketRepo.AssignTicket(ticketID, toAgentUserID); err != nil {
			return err
		}
		statusVersion, statusChanged, err := ticketRepo.UpdateTicketStatusForUpdate(conversation, "in_progress")
		if err != nil {
			return err
		}
		assignedAt := time.Now().UTC()
		state, err := ticketRepo.ResetCustomerServiceInboxAssignmentState(ticketID, toAgentUserID, assignedAt)
		if err != nil {
			return err
		}

		event := CustomerServiceRealtimeEvent{
			Type:           CustomerServiceEventAssigned,
			EventID:        CustomerServiceConversationAssignedEventID(ticketID, toAgentUserID, state.AssignmentVersion),
			Audience:       CustomerServiceRealtimeAudienceBackoffice,
			TicketID:       ticketID,
			ConversationID: ticketConversationID(conversation),
			OccurredAt:     assignedAt,
			Actor:          CustomerServiceRealtimeActor{Kind: "agent", UserID: &fromAgentUserID},
			Payload: map[string]interface{}{
				"assigned_to":         toAgentUserID,
				"assigned_by_user_id": fromAgentUserID,
				"assignment_version":  state.AssignmentVersion,
				"status":              "in_progress",
			},
		}
		if err := enqueueCustomerServiceRealtimeOutboxEvent(s.customerServiceRealtimeOutbox.WithTx(tx), conversation, event); err != nil {
			return err
		}
		events := []CustomerServiceRealtimeEvent{event}
		if statusChanged {
			previousStatus, ok := canonicalCustomerServiceLifecycleStatus(conversation.Status)
			if !ok {
				previousStatus = strings.TrimSpace(conversation.Status)
			}
			statusEvent := newCustomerServiceStatusChangedEvent(
				conversation,
				previousStatus,
				"in_progress",
				statusVersion,
				assignedAt,
				CustomerServiceRealtimeActor{Kind: "agent", UserID: &fromAgentUserID},
				"conversation_transfer",
			)
			if err := enqueueCustomerServiceRealtimeOutboxEvent(s.customerServiceRealtimeOutbox.WithTx(tx), conversation, statusEvent); err != nil {
				return err
			}
			events = append(events, statusEvent)
		}
		mutation = newCustomerServiceRealtimeMutation(events...)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return mutation, nil
}

// UpdateCustomerServiceConversationStatusForAgent applies one explicit
// lifecycle command. An optional archive flag is committed in the same
// transaction so "close and archive" and "reopen and restore" cannot split.
func (s *TicketService) UpdateCustomerServiceConversationStatusForAgent(ticketID uint, agentUserID uint, canViewAll bool, input CustomerServiceConversationStatusInput) (*CustomerServiceRealtimeMutation, uint, error) {
	if agentUserID == 0 {
		return nil, 0, ErrCustomerServiceAgentAccessDenied
	}
	targetStatus, ok := canonicalCustomerServiceLifecycleStatus(input.Status)
	if !ok {
		return nil, 0, ErrCustomerServiceInvalidStatus
	}
	if input.ExpectedStatusVersion == 0 {
		return nil, 0, ErrCustomerServiceStatusVersionRequired
	}
	reasonCode := strings.ToLower(strings.TrimSpace(input.ReasonCode))
	if !isCustomerServiceStatusReasonCode(reasonCode) {
		return nil, 0, ErrCustomerServiceInvalidStatus
	}

	var mutation *CustomerServiceRealtimeMutation
	statusVersion := input.ExpectedStatusVersion
	err := s.ticketRepo.WithinTx(func(ticketRepo *repository.TicketRepository, tx *gorm.DB) error {
		conversation, err := ticketRepo.FindTicketByIDForUpdate(ticketID)
		if err != nil {
			return err
		}
		if err := validateAgentCustomerServiceConversation(conversation, agentUserID, canViewAll); err != nil {
			return err
		}

		currentVersion := conversation.StatusVersion
		if currentVersion == 0 {
			currentVersion = 1
		}
		if currentVersion != input.ExpectedStatusVersion {
			return repository.ErrTicketStatusVersionConflict
		}
		currentStatus, currentStatusOK := canonicalCustomerServiceLifecycleStatus(conversation.Status)
		if !currentStatusOK {
			currentStatus = strings.TrimSpace(conversation.Status)
		}
		if !isAllowedCustomerServiceStatusTransition(currentStatus, targetStatus) {
			return ErrCustomerServiceInvalidStatusTransition
		}
		if s.customerServiceRealtimeOutbox == nil {
			return errors.New("customer-service realtime outbox is unavailable")
		}

		changedAt := time.Now().UTC()
		events := make([]CustomerServiceRealtimeEvent, 0, 2)
		statusVersion = currentVersion
		if conversation.Status != targetStatus {
			nextVersion, changed, err := ticketRepo.UpdateTicketStatusForUpdate(conversation, targetStatus)
			if err != nil {
				return err
			}
			statusVersion = nextVersion
			if changed {
				if targetStatus == "open" {
					metrics.CustomerServiceReopenedConversations.Inc()
				}
				event := newCustomerServiceStatusChangedEvent(conversation, currentStatus, targetStatus, nextVersion, changedAt, CustomerServiceRealtimeActor{Kind: "agent", UserID: &agentUserID}, reasonCode)
				if err := enqueueCustomerServiceRealtimeOutboxEvent(s.customerServiceRealtimeOutbox.WithTx(tx), conversation, event); err != nil {
					return err
				}
				events = append(events, event)
			}
		}

		if input.Archive != nil {
			event, changed, err := s.setCustomerServiceInboxArchivedInTx(ticketRepo, tx, conversation, agentUserID, *input.Archive, changedAt)
			if err != nil {
				return err
			}
			if changed {
				events = append(events, event)
			}
		}

		mutation = newCustomerServiceRealtimeMutation(events...)
		return nil
	})
	if err != nil {
		return nil, 0, err
	}
	return mutation, statusVersion, nil
}

// SetCustomerServiceConversationArchivedForAgent changes the current
// recipient's inbox visibility without mutating the global lifecycle.
func (s *TicketService) SetCustomerServiceConversationArchivedForAgent(ticketID uint, agentUserID uint, canViewAll bool, archived bool) (*CustomerServiceRealtimeMutation, error) {
	if agentUserID == 0 {
		return nil, ErrCustomerServiceAgentAccessDenied
	}
	var mutation *CustomerServiceRealtimeMutation
	err := s.ticketRepo.WithinTx(func(ticketRepo *repository.TicketRepository, tx *gorm.DB) error {
		conversation, err := ticketRepo.FindTicketByIDForUpdate(ticketID)
		if err != nil {
			return err
		}
		if err := validateAgentCustomerServiceConversation(conversation, agentUserID, canViewAll); err != nil {
			return err
		}
		if s.customerServiceRealtimeOutbox == nil {
			return errors.New("customer-service realtime outbox is unavailable")
		}

		event, changed, err := s.setCustomerServiceInboxArchivedInTx(ticketRepo, tx, conversation, agentUserID, archived, time.Now().UTC())
		if err != nil {
			return err
		}
		if !changed {
			return nil
		}
		mutation = newCustomerServiceRealtimeMutation(event)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return mutation, nil
}

// ArchiveCustomerServiceConversationsForAgent atomically archives a bounded,
// de-duplicated selection. Ticket rows are locked in ascending order so two
// bulk requests cannot deadlock by visiting the same conversations differently.
func (s *TicketService) ArchiveCustomerServiceConversationsForAgent(ticketIDs []uint, agentUserID uint, canViewAll bool) (CustomerServiceBulkArchiveResult, error) {
	if agentUserID == 0 {
		return CustomerServiceBulkArchiveResult{}, ErrCustomerServiceAgentAccessDenied
	}
	if len(ticketIDs) == 0 {
		return CustomerServiceBulkArchiveResult{}, nil
	}
	if len(ticketIDs) > 100 {
		return CustomerServiceBulkArchiveResult{}, ErrCustomerServiceBulkArchiveLimitExceeded
	}

	uniqueIDs := make([]uint, 0, len(ticketIDs))
	seen := make(map[uint]struct{}, len(ticketIDs))
	for _, ticketID := range ticketIDs {
		if ticketID == 0 {
			continue
		}
		if _, exists := seen[ticketID]; exists {
			continue
		}
		seen[ticketID] = struct{}{}
		uniqueIDs = append(uniqueIDs, ticketID)
	}
	if len(uniqueIDs) == 0 {
		return CustomerServiceBulkArchiveResult{}, nil
	}
	sort.Slice(uniqueIDs, func(i, j int) bool { return uniqueIDs[i] < uniqueIDs[j] })

	result := CustomerServiceBulkArchiveResult{ArchivedConversationIDs: make([]uint, 0, len(uniqueIDs))}
	err := s.ticketRepo.WithinTx(func(ticketRepo *repository.TicketRepository, tx *gorm.DB) error {
		if s.customerServiceRealtimeOutbox == nil {
			return errors.New("customer-service realtime outbox is unavailable")
		}
		events := make([]CustomerServiceRealtimeEvent, 0, len(uniqueIDs))
		for _, ticketID := range uniqueIDs {
			conversation, err := ticketRepo.FindTicketByIDForUpdate(ticketID)
			if err != nil {
				return err
			}
			if err := validateAgentCustomerServiceConversation(conversation, agentUserID, canViewAll); err != nil {
				return err
			}
			event, changed, err := s.setCustomerServiceInboxArchivedInTx(ticketRepo, tx, conversation, agentUserID, true, time.Now().UTC())
			if err != nil {
				return err
			}
			if !changed {
				continue
			}
			result.ArchivedConversationIDs = append(result.ArchivedConversationIDs, ticketID)
			events = append(events, event)
		}
		result.Mutation = newCustomerServiceRealtimeMutation(events...)
		return nil
	})
	if err != nil {
		return CustomerServiceBulkArchiveResult{}, err
	}
	return result, nil
}

func (s *TicketService) setCustomerServiceInboxArchivedInTx(ticketRepo *repository.TicketRepository, tx *gorm.DB, conversation *ticket.Ticket, agentUserID uint, archived bool, changedAt time.Time) (CustomerServiceRealtimeEvent, bool, error) {
	state, changed, err := ticketRepo.SetCustomerServiceInboxArchived(conversation.ID, agentUserID, archived, changedAt)
	if err != nil || !changed {
		return CustomerServiceRealtimeEvent{}, changed, err
	}
	event := CustomerServiceRealtimeEvent{
		Type:           CustomerServiceEventInboxStateChanged,
		EventID:        CustomerServiceConversationInboxStateChangedEventID(conversation.ID, agentUserID, state.AssignmentVersion, archived, changedAt),
		Audience:       CustomerServiceRealtimeAudienceBackoffice,
		TicketID:       conversation.ID,
		ConversationID: ticketConversationID(conversation),
		OccurredAt:     changedAt,
		Actor:          CustomerServiceRealtimeActor{Kind: "agent", UserID: &agentUserID},
		Payload: map[string]interface{}{
			"recipient_user_id":  agentUserID,
			"archived":           archived,
			"archived_at":        state.ArchivedAt,
			"assignment_version": state.AssignmentVersion,
		},
	}
	if err := enqueueCustomerServiceRealtimeOutboxEvent(s.customerServiceRealtimeOutbox.WithTx(tx), conversation, event); err != nil {
		return CustomerServiceRealtimeEvent{}, false, err
	}
	if archived {
		metrics.CustomerServiceArchivedConversations.Inc()
	}
	return event, true, nil
}

func (s *TicketService) getAgentAccessibleCustomerServiceConversation(ticketID uint, agentUserID uint, canViewAll bool) (*ticket.Ticket, error) {
	if ticketID == 0 {
		return nil, ErrCustomerServiceAgentAccessDenied
	}

	t, err := s.ticketRepo.FindTicketByID(ticketID)
	if err != nil {
		return nil, err
	}
	if err := validateAgentCustomerServiceConversation(t, agentUserID, canViewAll); err != nil {
		return nil, err
	}
	return t, nil
}

func validateAgentCustomerServiceConversation(t *ticket.Ticket, agentUserID uint, canViewAll bool) error {
	if t == nil {
		return ErrCustomerServiceAgentAccessDenied
	}
	if t.Category != customerServiceTicketCategory {
		return ErrCustomerServiceAgentAccessDenied
	}
	if canViewAll {
		return nil
	}
	if agentUserID > 0 && t.AssignedTo == agentUserID {
		return nil
	}
	return ErrCustomerServiceAgentAccessDenied
}

func canonicalCustomerServiceLifecycleStatus(status string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "open", "pending", "":
		return "open", true
	case "in_progress", "active":
		return "in_progress", true
	case "resolved":
		return "resolved", true
	case "closed":
		return "closed", true
	default:
		return "", false
	}
}

func isAllowedCustomerServiceStatusTransition(from, to string) bool {
	if from == to {
		return true
	}
	switch from {
	case "open":
		return to == "in_progress" || to == "resolved" || to == "closed"
	case "in_progress":
		return to == "resolved" || to == "closed"
	case "resolved":
		return to == "closed" || to == "open"
	case "closed":
		return to == "open" || to == "in_progress"
	default:
		return false
	}
}

func newCustomerServiceStatusChangedEvent(conversation *ticket.Ticket, previousStatus, status string, statusVersion uint, changedAt time.Time, actor CustomerServiceRealtimeActor, reasonCode string) CustomerServiceRealtimeEvent {
	return CustomerServiceRealtimeEvent{
		Type:           CustomerServiceEventStatusChanged,
		EventID:        CustomerServiceConversationStatusChangedEventID(conversation.ID, statusVersion),
		Audience:       CustomerServiceRealtimeAudienceBackoffice,
		TicketID:       conversation.ID,
		ConversationID: ticketConversationID(conversation),
		OccurredAt:     changedAt,
		Actor:          actor,
		Payload: map[string]interface{}{
			"previous_status": previousStatus,
			"status":          status,
			"status_version":  statusVersion,
			"reason_code":     customerServiceStatusReasonCode(reasonCode),
		},
	}
}

func customerServiceStatusReasonCode(reason string) string {
	switch strings.ToLower(strings.TrimSpace(reason)) {
	case customerServiceStatusReasonSameOwnerTransfer,
		customerServiceStatusReasonCustomerMessage,
		customerServiceStatusReasonOperatorReopen,
		customerServiceStatusReasonOperatorResolve,
		customerServiceStatusReasonCloseAndArchive:
		return strings.ToLower(strings.TrimSpace(reason))
	default:
		return customerServiceStatusReasonManualChange
	}
}

func isCustomerServiceStatusReasonCode(reason string) bool {
	switch strings.ToLower(strings.TrimSpace(reason)) {
	case customerServiceStatusReasonManualChange,
		customerServiceStatusReasonSameOwnerTransfer,
		customerServiceStatusReasonCustomerMessage,
		customerServiceStatusReasonOperatorReopen,
		customerServiceStatusReasonOperatorResolve,
		customerServiceStatusReasonCloseAndArchive:
		return true
	default:
		return false
	}
}

func (s *TicketService) HasPublicCustomerServiceConversation(owner CustomerServiceOwner) (bool, string, uint, error) {
	t, err := s.findCustomerServiceConversationByOwner(owner)
	if repository.IsRecordNotFound(err) {
		return false, "", 0, nil
	}
	if err != nil {
		return false, "", 0, err
	}
	return true, ticketConversationID(t), t.AssignedTo, nil
}

func (s *TicketService) GetOrCreatePublicCustomerServiceConversation(owner CustomerServiceOwner, agentID uint) (*ticket.Ticket, error) {
	owner = normalizeCustomerServiceOwner(owner)
	if !owner.Valid() {
		return nil, ErrCustomerServiceOwnerRequired
	}

	t, err := s.findCustomerServiceConversationByOwner(owner)
	if err == nil {
		if err := s.updateCustomerServiceConversationOwner(t, owner, agentID); err != nil {
			return nil, err
		}
		return t, nil
	}
	if !repository.IsRecordNotFound(err) {
		return nil, err
	}

	persistedUserID, err := s.customerServicePersistedUserID(owner.UserID, agentID)
	if err != nil {
		return nil, err
	}

	conversationID := uuid.NewString()
	t = &ticket.Ticket{
		UserID:             persistedUserID,
		CustomerUserID:     owner.UserID,
		ConversationID:     &conversationID,
		VisitorSessionHash: owner.VisitorSessionHash,
		Subject:            "Customer service chat",
		Category:           customerServiceTicketCategory,
		Priority:           "medium",
		Status:             "open",
		AssignedTo:         agentID,
		Tags:               customerServiceConversationTag(conversationID),
	}
	if err := s.createTicket(t); err != nil {
		return nil, err
	}

	return t, nil
}

func (s *TicketService) AddPublicCustomerServiceMessage(conversationID string, owner CustomerServiceOwner, message string, agentID uint, messageType string, metadata string, attachments string, mediaBindings ...ticket.CustomerServiceMessageMediaAttachmentBindingRequest) (*ticket.Ticket, *ticket.TicketMessage, error) {
	conversation, persistedMessage, _, err := s.AddPublicCustomerServiceMessageWithIdempotencyKey(
		conversationID, owner, "", message, agentID, messageType, metadata, attachments, mediaBindings...,
	)
	return conversation, persistedMessage, err
}

func (s *TicketService) AddPublicCustomerServiceMessageWithIdempotencyKey(
	conversationID string,
	owner CustomerServiceOwner,
	clientMessageID string,
	message string,
	agentID uint,
	messageType string,
	metadata string,
	attachments string,
	mediaBindings ...ticket.CustomerServiceMessageMediaAttachmentBindingRequest,
) (*ticket.Ticket, *ticket.TicketMessage, bool, error) {
	t, err := s.getOrCreateAccessibleCustomerServiceConversation(conversationID, owner, agentID)
	if err != nil {
		return nil, nil, false, err
	}
	clientMessageID = strings.TrimSpace(clientMessageID)
	payloadHash, err := customerServiceMessagePayloadHash(message, messageType, metadata, attachments, mediaBindings)
	if err != nil {
		return nil, nil, false, err
	}

	msg := &ticket.TicketMessage{
		TicketID:                         t.ID,
		ClientMessagePayloadHash:         payloadHash,
		UserID:                           owner.UserID,
		IsStaff:                          false,
		Content:                          message,
		MessageType:                      normalizeCustomerServiceMessageType(messageType),
		Metadata:                         metadata,
		Attachments:                      attachments,
		IsRead:                           false,
		IsInternal:                       false,
		RequestedMediaAttachmentBindings: mediaBindings,
	}
	if clientMessageID != "" {
		msg.ClientMessageID = &clientMessageID
	}
	actor := CustomerServiceRealtimeActor{
		Kind:      "customer",
		UserID:    owner.UserID,
		Anonymous: owner.UserID == nil,
	}
	replayed, err := s.persistCustomerServiceMessageWithReplay(t, msg, actor)
	if err != nil && clientMessageID != "" {
		// A unique-key conflict can occur if a retry reaches a replica before it
		// observes the first transaction's ticket lock. Resolve it from the row
		// committed by that request after the failed transaction has rolled back.
		existing, lookupErr := s.ticketRepo.FindCustomerServiceMessageByClientMessageID(t.ID, clientMessageID)
		if lookupErr == nil {
			if existing.ClientMessagePayloadHash != payloadHash {
				return nil, nil, false, ErrCustomerServiceMessageIdempotencyConflict
			}
			return t, existing, true, nil
		}
	}
	if err != nil {
		return nil, nil, false, err
	}

	return t, msg, replayed, nil
}

func (s *TicketService) persistCustomerServiceMessage(
	conversation *ticket.Ticket,
	message *ticket.TicketMessage,
	actor CustomerServiceRealtimeActor,
	agentViewAllScopes ...bool,
) error {
	_, err := s.persistCustomerServiceMessageWithReplay(conversation, message, actor, agentViewAllScopes...)
	return err
}

func (s *TicketService) persistCustomerServiceMessageWithReplay(
	conversation *ticket.Ticket,
	message *ticket.TicketMessage,
	actor CustomerServiceRealtimeActor,
	agentViewAllScopes ...bool,
) (bool, error) {
	if s == nil || s.ticketRepo == nil {
		return false, errors.New("customer-service ticket repository is unavailable")
	}
	if conversation == nil || conversation.ID == 0 || message == nil {
		return false, errors.New("customer-service message and conversation are required")
	}

	if s.customerServiceRealtimeOutbox == nil {
		return false, errors.New("customer-service realtime outbox is unavailable")
	}

	replayed := false
	err := s.ticketRepo.WithinTx(func(ticketRepo *repository.TicketRepository, tx *gorm.DB) error {
		current, err := ticketRepo.FindTicketByIDForUpdate(conversation.ID)
		if err != nil {
			return err
		}
		if current.Category != customerServiceTicketCategory {
			return ErrCustomerServiceConversationAccessDenied
		}
		if actor.Kind == "agent" {
			if actor.UserID == nil {
				return ErrCustomerServiceAgentAccessDenied
			}
			canViewAll := len(agentViewAllScopes) > 0 && agentViewAllScopes[0]
			if err := validateAgentCustomerServiceConversation(current, *actor.UserID, canViewAll); err != nil {
				return err
			}
		}
		if actor.Kind == "customer" && !customerServiceOwnerMatches(current, CustomerServiceOwner{UserID: actor.UserID, VisitorSessionHash: conversation.VisitorSessionHash}) {
			return ErrCustomerServiceConversationAccessDenied
		}
		if message.ClientMessageID != nil {
			existing, lookupErr := ticketRepo.FindCustomerServiceMessageByClientMessageID(current.ID, *message.ClientMessageID)
			if lookupErr == nil {
				if existing.ClientMessagePayloadHash != message.ClientMessagePayloadHash {
					return ErrCustomerServiceMessageIdempotencyConflict
				}
				*message = *existing
				replayed = true
				return nil
			}
			if !repository.IsRecordNotFound(lookupErr) {
				return lookupErr
			}
		}
		if len(message.RequestedMediaAttachmentBindings) > 0 {
			if len(parseCustomerServiceMessageAttachmentReferences(message.Attachments)) > 0 {
				return repository.ErrCustomerServiceAttachmentBindingUnavailable
			}
			message.AttachmentReferenceFormat = ticket.TicketMessageMediaAssetBindings
			message.Attachments = ""
			if message.MessageType == "image" || message.MessageType == "video" {
				message.Metadata = customerServiceMessageMetadataWithoutDuplicateAttachmentURLs(message.Metadata)
			}
		}
		identity, identityErr := customerServiceMessageAttachmentBindingActorIdentity(current, actor)
		if identityErr != nil {
			return identityErr
		}
		if err := ticketRepo.CreateCustomerServiceMessageAndBindMediaWithinTransaction(message, identity); err != nil {
			return err
		}

		changedAt := time.Now().UTC()
		additionalEvents := make([]CustomerServiceRealtimeEvent, 0, 2)
		if actor.Kind == "agent" && actor.UserID != nil {
			if _, _, err := ticketRepo.AdvanceCustomerServiceInboxRead(current.ID, *actor.UserID, changedAt); err != nil {
				return err
			}
		}
		if actor.Kind == "customer" && current.AssignedTo > 0 {
			state, archiveCleared, err := ticketRepo.RecordCustomerServiceInboxCustomerMessageWithState(
				current.ID,
				current.AssignedTo,
				message.ID,
			)
			if err != nil {
				return err
			}
			if archiveCleared {
				event := CustomerServiceRealtimeEvent{
					Type:           CustomerServiceEventInboxStateChanged,
					EventID:        CustomerServiceConversationInboxStateChangedEventID(current.ID, current.AssignedTo, state.AssignmentVersion, false, changedAt),
					Audience:       CustomerServiceRealtimeAudienceBackoffice,
					TicketID:       current.ID,
					ConversationID: ticketConversationID(current),
					OccurredAt:     changedAt,
					Actor:          actor,
					Payload: map[string]interface{}{
						"recipient_user_id":  current.AssignedTo,
						"archived":           false,
						"archived_at":        nil,
						"assignment_version": state.AssignmentVersion,
						"reason_code":        customerServiceStatusReasonCustomerMessage,
					},
				}
				additionalEvents = append(additionalEvents, event)
			}
		}

		currentStatus, _ := canonicalCustomerServiceLifecycleStatus(current.Status)
		targetStatus := ""
		statusReasonCode := ""
		switch actor.Kind {
		case "customer":
			if currentStatus == "resolved" || currentStatus == "closed" {
				targetStatus = "open"
				statusReasonCode = customerServiceStatusReasonCustomerMessage
			}
		case "agent":
			if currentStatus == "open" || currentStatus == "closed" {
				targetStatus = "in_progress"
				statusReasonCode = customerServiceStatusReasonManualChange
			}
		}
		if targetStatus != "" && current.Status != targetStatus {
			statusVersion, changed, err := ticketRepo.UpdateTicketStatusForUpdate(current, targetStatus)
			if err != nil {
				return err
			}
			if changed {
				if targetStatus == "open" {
					metrics.CustomerServiceReopenedConversations.Inc()
				}
				additionalEvents = append(additionalEvents, newCustomerServiceStatusChangedEvent(current, currentStatus, targetStatus, statusVersion, changedAt, actor, statusReasonCode))
			}
		} else if err := ticketRepo.TouchTicket(current.ID, changedAt); err != nil {
			return err
		}

		if err := enqueueCustomerServiceMessageCreatedOutboxEvent(
			s.customerServiceRealtimeOutbox.WithTx(tx),
			current,
			message,
			actor,
		); err != nil {
			return err
		}
		for _, event := range additionalEvents {
			if err := enqueueCustomerServiceRealtimeOutboxEvent(s.customerServiceRealtimeOutbox.WithTx(tx), current, event); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return false, err
	}
	return replayed, nil
}

func customerServiceMessagePayloadHash(
	message string,
	messageType string,
	metadata string,
	attachments string,
	mediaBindings []ticket.CustomerServiceMessageMediaAttachmentBindingRequest,
) (string, error) {
	requestPayload, err := json.Marshal(struct {
		Message       string                                                       `json:"message"`
		MessageType   string                                                       `json:"message_type"`
		Metadata      string                                                       `json:"metadata"`
		Attachments   string                                                       `json:"attachments"`
		MediaBindings []ticket.CustomerServiceMessageMediaAttachmentBindingRequest `json:"media_bindings"`
	}{
		Message:       message,
		MessageType:   normalizeCustomerServiceMessageType(messageType),
		Metadata:      metadata,
		Attachments:   attachments,
		MediaBindings: mediaBindings,
	})
	if err != nil {
		return "", err
	}
	payloadHash := sha256.Sum256(requestPayload)
	return hex.EncodeToString(payloadHash[:]), nil
}

func (s *TicketService) GetPublicCustomerServiceMessages(conversationID string, owner CustomerServiceOwner, limit, offset int) ([]ticket.TicketMessage, error) {
	t, err := s.getAccessibleCustomerServiceConversation(conversationID, owner)
	if err != nil {
		return nil, err
	}
	if offset < 0 {
		offset = 0
	}
	if limit < 1 || limit > 100 {
		limit = 50
	}
	return s.ticketRepo.FindMessagesByTicketID(t.ID, limit, offset)
}

func (s *TicketService) GetPublicCustomerServiceMessagesPage(conversationID string, owner CustomerServiceOwner, limit, offset int) ([]ticket.TicketMessage, int64, error) {
	t, err := s.getAccessibleCustomerServiceConversation(conversationID, owner)
	if err != nil {
		return nil, 0, err
	}
	if offset < 0 {
		offset = 0
	}
	if limit < 1 || limit > 100 {
		limit = 50
	}
	total, err := s.ticketRepo.CountMessagesByTicketID(t.ID)
	if err != nil {
		return nil, 0, err
	}
	messages, err := s.ticketRepo.FindMessagesByTicketID(t.ID, limit, offset)
	return messages, total, err
}

func (s *TicketService) GetPublicCustomerServiceMessagesByCursor(
	conversationID string,
	owner CustomerServiceOwner,
	limit int,
	before, after *CustomerServiceMessageCursor,
) (CustomerServiceMessageCursorPage, error) {
	conversation, err := s.getAccessibleCustomerServiceConversation(conversationID, owner)
	if err != nil {
		return CustomerServiceMessageCursorPage{}, err
	}
	if before != nil && after != nil {
		return CustomerServiceMessageCursorPage{}, gorm.ErrInvalidData
	}

	var beforeCursor *repository.TicketMessageCursor
	if before != nil {
		beforeCursor = &repository.TicketMessageCursor{CreatedAt: before.CreatedAt, ID: before.ID}
	}
	var afterCursor *repository.TicketMessageCursor
	if after != nil {
		afterCursor = &repository.TicketMessageCursor{CreatedAt: after.CreatedAt, ID: after.ID}
	}
	page, err := s.ticketRepo.FindMessagesByTicketIDCursor(conversation.ID, limit, beforeCursor, afterCursor)
	if err != nil {
		return CustomerServiceMessageCursorPage{}, err
	}
	total, err := s.ticketRepo.CountMessagesByTicketID(conversation.ID)
	if err != nil {
		return CustomerServiceMessageCursorPage{}, err
	}
	return CustomerServiceMessageCursorPage{
		Messages: page.Messages,
		Total:    total,
		HasMore:  page.HasMore,
		HasOlder: page.HasOlder,
		HasNewer: page.HasNewer,
	}, nil
}

func (s *TicketService) GetPublicCustomerServiceConversation(conversationID string, owner CustomerServiceOwner) (*ticket.Ticket, error) {
	return s.getAccessibleCustomerServiceConversation(conversationID, owner)
}

func (s *TicketService) GetPublicCustomerServiceUnreadSummaryForConversation(
	conversationID string,
	owner CustomerServiceOwner,
) (CustomerServiceUnreadSummary, error) {
	conversation, err := s.getAccessibleCustomerServiceConversation(conversationID, owner)
	if err != nil {
		return CustomerServiceUnreadSummary{}, err
	}
	return s.customerServiceUnreadSummary(conversation)
}

func (s *TicketService) GetPublicCustomerServiceUnreadSummaryForOwner(
	owner CustomerServiceOwner,
) (CustomerServiceUnreadSummary, error) {
	owner = normalizeCustomerServiceOwner(owner)
	if !owner.Valid() {
		return CustomerServiceUnreadSummary{}, nil
	}

	conversation, err := s.findCustomerServiceConversationByOwner(owner)
	if repository.IsRecordNotFound(err) {
		return CustomerServiceUnreadSummary{}, nil
	}
	if err != nil {
		return CustomerServiceUnreadSummary{}, err
	}
	return s.customerServiceUnreadSummary(conversation)
}

func (s *TicketService) customerServiceUnreadSummary(
	conversation *ticket.Ticket,
) (CustomerServiceUnreadSummary, error) {
	if conversation == nil {
		return CustomerServiceUnreadSummary{}, nil
	}
	unreadCount, err := s.ticketRepo.CountUnreadCustomerServiceAgentMessages(
		conversation.ID,
		conversation.CustomerLastReadMessageID,
	)
	if err != nil {
		return CustomerServiceUnreadSummary{}, err
	}
	return CustomerServiceUnreadSummary{
		ConversationID:    ticketConversationID(conversation),
		LastReadMessageID: conversation.CustomerLastReadMessageID,
		UnreadCount:       unreadCount,
	}, nil
}

func (s *TicketService) CanAccessCustomerServiceConversation(conversationID string, owner CustomerServiceOwner) (bool, error) {
	_, err := s.getAccessibleCustomerServiceConversation(conversationID, owner)
	if err == nil {
		return true, nil
	}
	if errors.Is(err, ErrCustomerServiceConversationAccessDenied) || repository.IsRecordNotFound(err) {
		return false, nil
	}
	return false, err
}

func (s *TicketService) getOrCreateAccessibleCustomerServiceConversation(conversationID string, owner CustomerServiceOwner, agentID uint) (*ticket.Ticket, error) {
	conversationID = strings.TrimSpace(conversationID)
	if conversationID == "" {
		return s.GetOrCreatePublicCustomerServiceConversation(owner, agentID)
	}

	t, err := s.getAccessibleCustomerServiceConversation(conversationID, owner)
	if err != nil {
		return nil, err
	}
	if err := s.updateCustomerServiceConversationOwner(t, normalizeCustomerServiceOwner(owner), agentID); err != nil {
		return nil, err
	}
	return t, nil
}

func (s *TicketService) getAccessibleCustomerServiceConversation(conversationID string, owner CustomerServiceOwner) (*ticket.Ticket, error) {
	owner = normalizeCustomerServiceOwner(owner)
	if strings.TrimSpace(conversationID) == "" || !owner.Valid() {
		return nil, ErrCustomerServiceConversationAccessDenied
	}

	t, err := s.ticketRepo.FindCustomerServiceConversationByConversationID(strings.TrimSpace(conversationID))
	if err != nil {
		if repository.IsRecordNotFound(err) {
			return nil, ErrCustomerServiceConversationAccessDenied
		}
		return nil, err
	}

	if customerServiceOwnerMatches(t, owner) {
		return t, nil
	}
	return nil, ErrCustomerServiceConversationAccessDenied
}

func (s *TicketService) findCustomerServiceConversationByOwner(owner CustomerServiceOwner) (*ticket.Ticket, error) {
	owner = normalizeCustomerServiceOwner(owner)
	if !owner.Valid() {
		return nil, repository.ErrRecordNotFound
	}

	if owner.UserID != nil {
		t, err := s.ticketRepo.FindCustomerServiceConversationByOwner(owner.UserID, "")
		if err == nil {
			return t, nil
		}
		if !repository.IsRecordNotFound(err) {
			return nil, err
		}
		return nil, repository.ErrRecordNotFound
	}

	if owner.VisitorSessionHash != "" {
		return s.ticketRepo.FindCustomerServiceConversationByOwner(nil, owner.VisitorSessionHash)
	}

	return nil, repository.ErrRecordNotFound
}

func (s *TicketService) updateCustomerServiceConversationOwner(t *ticket.Ticket, owner CustomerServiceOwner, agentID uint) error {
	changed := false
	assignmentChanged := false
	if t.ConversationID == nil || strings.TrimSpace(*t.ConversationID) == "" {
		conversationID := uuid.NewString()
		t.ConversationID = &conversationID
		t.Tags = customerServiceConversationTag(conversationID)
		changed = true
	}
	if t.CustomerUserID == nil && owner.UserID != nil {
		t.CustomerUserID = owner.UserID
		changed = true
	}
	if t.VisitorSessionHash == "" && owner.VisitorSessionHash != "" {
		t.VisitorSessionHash = owner.VisitorSessionHash
		changed = true
	}
	if agentID > 0 && t.AssignedTo != agentID {
		t.AssignedTo = agentID
		changed = true
		assignmentChanged = true
	}
	if t.UserID == 0 {
		persistedUserID, err := s.customerServicePersistedUserID(owner.UserID, agentID)
		if err != nil {
			return err
		}
		t.UserID = persistedUserID
		changed = true
	}
	if !changed {
		return nil
	}
	if assignmentChanged {
		return s.ticketRepo.WithinTx(func(ticketRepo *repository.TicketRepository, _ *gorm.DB) error {
			if err := ticketRepo.UpdateTicket(t); err != nil {
				return err
			}
			return ticketRepo.ResetCustomerServiceInboxAssignment(t.ID, agentID, time.Now().UTC())
		})
	}
	return s.ticketRepo.UpdateTicket(t)
}

func (s *TicketService) customerServicePersistedUserID(userID *uint, agentID uint) (uint, error) {
	if userID != nil && *userID > 0 {
		return *userID, nil
	}
	if agentID > 0 {
		return agentID, nil
	}

	agents, err := s.ListCustomerServiceAgentProfiles(1)
	if err != nil {
		return 0, err
	}
	if len(agents) > 0 && agents[0].UserID != nil && *agents[0].UserID > 0 {
		return *agents[0].UserID, nil
	}

	// A public visitor message must still be persisted when the optional
	// customer-service profile layer has not been configured yet. The tickets
	// schema requires a real user_id, so fall back to the first active support
	// account while leaving the conversation unassigned.
	fallbackAgents, err := s.ListCustomerServiceAgents(1)
	if err != nil {
		return 0, err
	}
	if len(fallbackAgents) == 0 {
		return 0, errors.New("no active customer service user configured")
	}
	return fallbackAgents[0].ID, nil
}

func normalizeCustomerServiceOwner(owner CustomerServiceOwner) CustomerServiceOwner {
	owner.VisitorSessionHash = strings.TrimSpace(owner.VisitorSessionHash)
	if owner.UserID != nil && *owner.UserID == 0 {
		owner.UserID = nil
	}
	return owner
}

func (owner CustomerServiceOwner) Valid() bool {
	return owner.UserID != nil || strings.TrimSpace(owner.VisitorSessionHash) != ""
}

func customerServiceOwnerMatches(t *ticket.Ticket, owner CustomerServiceOwner) bool {
	if t == nil {
		return false
	}
	if t.CustomerUserID != nil {
		return owner.UserID != nil && *t.CustomerUserID == *owner.UserID
	}
	return owner.UserID == nil && owner.VisitorSessionHash != "" && t.VisitorSessionHash == owner.VisitorSessionHash
}

func ticketConversationID(t *ticket.Ticket) string {
	if t == nil || t.ConversationID == nil {
		return ""
	}
	return strings.TrimSpace(*t.ConversationID)
}

func (s *TicketService) ListCustomerServiceAgents(limit int) ([]user.User, error) {
	return s.userRepo.FindCustomerServiceAgents(limit)
}

func (s *TicketService) ListCustomerServiceAgentProfiles(limit int) ([]user.AgentProfile, error) {
	return s.userRepo.FindCustomerServiceAgentProfiles(limit)
}

func (s *TicketService) ListCustomerServiceAgentGroups(limit int, includeInactive bool) ([]user.AgentGroup, error) {
	return s.userRepo.FindCustomerServiceAgentGroups(limit, includeInactive)
}

func customerServiceConversationTag(conversationID string) string {
	return "conversation_id:" + conversationID
}

func normalizeCustomerServiceMessageType(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	switch value {
	case "product", "order", "image", "link", "video", "faq", "config_confirm", "wheelset_selection_request":
		return value
	default:
		return "text"
	}
}
