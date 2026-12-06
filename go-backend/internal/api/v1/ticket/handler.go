package ticket

import (
	"commerce-platform/internal/api/realtime"
	"commerce-platform/internal/pkg/email"
	"commerce-platform/internal/service"
)

type Handler struct {
	ticketService                 *service.TicketService
	mediaService                  *service.MediaService
	conversationAttachmentUploads *service.CustomerServiceConversationAttachmentUploadService
	conversationAttachmentAccess  *service.CustomerServiceConversationMessageAttachmentAccessService
	visitorProfileService         *service.VisitorProfileService
	customerServiceEvents         *service.CustomerServiceEventHub
	partnershipInquiryEmail       email.EmailService
	allowedOrigins                []string
	visitorSecret                 []byte
	webSocketLimiter              *realtime.CustomerServiceWebSocketLimiter
}

type Options struct {
	MediaService                    *service.MediaService
	AllowedOrigins                  []string
	VisitorSecret                   string
	VisitorProfileService           *service.VisitorProfileService
	CustomerServiceEvents           *service.CustomerServiceEventHub
	PartnershipInquiryEmail         email.EmailService
	CustomerServiceWebSocketLimiter *realtime.CustomerServiceWebSocketLimiter
}

func NewHandler(ticketService *service.TicketService, opts ...Options) *Handler {
	options := Options{}
	if len(opts) > 0 {
		options = opts[0]
	}
	return &Handler{
		ticketService:                 ticketService,
		mediaService:                  options.MediaService,
		conversationAttachmentUploads: service.NewCustomerServiceConversationAttachmentUploadService(ticketService, options.MediaService),
		conversationAttachmentAccess:  service.NewCustomerServiceConversationMessageAttachmentAccessService(ticketService, options.MediaService),
		visitorProfileService:         options.VisitorProfileService,
		customerServiceEvents:         options.CustomerServiceEvents,
		partnershipInquiryEmail:       options.PartnershipInquiryEmail,
		allowedOrigins:                append([]string(nil), options.AllowedOrigins...),
		visitorSecret:                 []byte(options.VisitorSecret),
		webSocketLimiter:              options.CustomerServiceWebSocketLimiter,
	}
}
