// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package delivery

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	auditclient "go.microcore.dev/audit-sdk/client"
	notificationservicev1 "go.microcore.dev/notification-contract/gen/microcore/notification/service/v1"
	"go.microcore.dev/notification-service/pkg/domain"
	"go.microcore.dev/notification-service/pkg/port/inbound/delivery"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type (
	// AdapterConfig provides delivery GRPC adapter handler configuration.
	AdapterConfig struct {
		Logger      *slog.Logger
		Service     delivery.Delivery
		AuditClient auditclient.Client
	}

	// Adapter implements the gRPC DeliveryServiceServer and delegates requests to
	// the delivery usecase service.
	Adapter struct {
		notificationservicev1.UnimplementedDeliveryServiceServer
		logger      *slog.Logger
		service     delivery.Delivery
		auditClient auditclient.Client
	}
)

// NewAdapter returns a new gRPC delivery adapter.
func NewAdapter(config *AdapterConfig) notificationservicev1.DeliveryServiceServer {
	return &Adapter{
		logger:      config.Logger,
		service:     config.Service,
		auditClient: config.AuditClient,
	}
}

// SendEmail handles gRPC SendEmail requests and forwards them to the
// delivery service after mapping the request to domain types.
func (a *Adapter) SendEmail(
	ctx context.Context,
	req *notificationservicev1.SendEmailRequest,
) (*notificationservicev1.SendEmailResponse, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"id":          req.GetId(),
		"template_id": req.GetTemplateId(),
		"to_email":    req.GetToEmail(),
		"scheduled":   req.GetScheduled().String(),
	}

	// Send email
	item, err := a.service.SendEmail(
		ctx,
		delivery.SendEmailData{
			ID:         req.GetId(),
			TemplateID: req.GetTemplateId(),
			ToEmail:    req.GetToEmail(),
			Variables:  req.GetVariables().AsMap(),
			Metadata:   req.GetMetadata().AsMap(),
			Scheduled:  req.GetScheduled().AsTime(),
			Source:     delivery.SendSourceGRPC,
		},
	)
	if err != nil {
		a.auditClient.Log(
			ctx,
			&auditclient.WriteData{
				Operation: nil,
				Actor:     nil,
				Metadata:  auditmd,
				Status:    auditclient.StatusError,
				Result: map[string]any{
					"error": err.Error(),
				},
			},
		)

		return nil, fmt.Errorf("send email: %w", err)
	}

	a.auditClient.Log(
		ctx,
		&auditclient.WriteData{
			Operation: nil,
			Actor:     nil,
			Metadata:  auditmd,
			Status:    auditclient.StatusSuccess,
			Result:    nil,
		},
	)

	// Make res
	del, err := a.mapDelivery(item)
	if err != nil {
		return nil, fmt.Errorf("map email delivery: %w (%s)", err, item.ID)
	}

	return &notificationservicev1.SendEmailResponse{
		Delivery: del,
	}, nil
}

// SendTelegram handles gRPC SendTelegram requests and forwards them to the
// delivery service after mapping the request to domain types.
func (a *Adapter) SendTelegram(
	ctx context.Context,
	req *notificationservicev1.SendTelegramRequest,
) (*notificationservicev1.SendTelegramResponse, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"id":          req.GetId(),
		"template_id": req.GetTemplateId(),
		"chat_id":     req.GetChatId(),
		"scheduled":   req.GetScheduled().String(),
	}

	// Send telegram
	item, err := a.service.SendTelegram(
		ctx,
		delivery.SendTelegramData{
			ID:         req.GetId(),
			TemplateID: req.GetTemplateId(),
			ChatID:     req.GetChatId(),
			Variables:  req.GetVariables().AsMap(),
			Metadata:   req.GetMetadata().AsMap(),
			Scheduled:  req.GetScheduled().AsTime(),
			Source:     delivery.SendSourceGRPC,
		},
	)
	if err != nil {
		a.auditClient.Log(
			ctx,
			&auditclient.WriteData{
				Operation: nil,
				Actor:     nil,
				Metadata:  auditmd,
				Status:    auditclient.StatusError,
				Result: map[string]any{
					"error": err.Error(),
				},
			},
		)

		return nil, fmt.Errorf("send telegram: %w", err)
	}

	a.auditClient.Log(
		ctx,
		&auditclient.WriteData{
			Operation: nil,
			Actor:     nil,
			Metadata:  auditmd,
			Status:    auditclient.StatusSuccess,
			Result:    nil,
		},
	)

	// Make res
	del, err := a.mapDelivery(item)
	if err != nil {
		return nil, fmt.Errorf("map telegram delivery: %w (%s)", err, item.ID)
	}

	return &notificationservicev1.SendTelegramResponse{
		Delivery: del,
	}, nil
}

// SearchDeliveries handles gRPC search requests and returns mapped delivery
// results from the delivery service.
func (a *Adapter) SearchDeliveries(
	ctx context.Context,
	req *notificationservicev1.SearchDeliveriesRequest,
) (*notificationservicev1.SearchDeliveriesResponse, error) {
	// Map channel filter
	channel := make([]domain.DeliveryChannel, len(req.GetChannel()))
	for i, c := range req.GetChannel() {
		channel[i] = domain.DeliveryChannel(notificationservicev1.DeliveryChannel_name[int32(c)])
	}

	// Map status filter
	status := make([]domain.DeliveryStatus, len(req.GetStatus()))
	for i, s := range req.GetStatus() {
		status[i] = domain.DeliveryStatus(notificationservicev1.DeliveryStatus_name[int32(s)])
	}

	const (
		paginationPage  = 1
		paginationLimit = 20
	)

	// Create pagination
	pagination := delivery.SearchDeliveriesPaginationData{
		Page:       paginationPage,
		Limit:      paginationLimit,
		SortBy:     "created",
		Descending: true,
	}
	if reqpag := req.GetPagination(); reqpag != nil {
		pagination.Page = reqpag.GetPage()
		pagination.Limit = reqpag.GetLimit()
		pagination.SortBy = reqpag.GetSortBy()
		pagination.Descending = reqpag.GetDescending()
	}

	// Serach deliveries
	results, err := a.service.SearchDeliveries(
		ctx,
		delivery.SearchDeliveriesData{
			Filter: delivery.SearchDeliveriesFilterData{
				ID:         req.GetId(),
				TemplateID: req.GetTemplateId(),
				Channel:    channel,
				Status:     status,
			},
			Pagination: pagination,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("search deliveries: %w", err)
	}

	// Make res
	items := make([]*notificationservicev1.Delivery, len(results.Items))
	for i, n := range results.Items {
		del, err := a.mapDelivery(&n)
		if err != nil {
			return nil, fmt.Errorf("map delivery: %w (%s)", err, n.ID)
		}

		items[i] = del
	}

	return &notificationservicev1.SearchDeliveriesResponse{
		Items: items,
		Pagination: &notificationservicev1.SearchDeliveriesResponse_Pagination{
			Page:       results.Page,
			Limit:      results.Limit,
			SortBy:     results.SortBy,
			Descending: results.Descending,
			Total:      results.Total,
		},
	}, nil
}

func (a *Adapter) mapDelivery(
	del *domain.Delivery,
) (*notificationservicev1.Delivery, error) {
	variables, err := structpb.NewStruct(del.Variables)
	if err != nil {
		return nil, fmt.Errorf("map variables: %w", err)
	}

	metadata, err := structpb.NewStruct(del.Metadata)
	if err != nil {
		return nil, fmt.Errorf("map metadata: %w", err)
	}

	events := make([]*notificationservicev1.Delivery_Event, len(del.Events))
	for i := range del.Events {
		event, err := a.mapDeliveryEvent(&del.Events[i])
		if err != nil {
			return nil, fmt.Errorf("map event: %w", err)
		}

		events[i] = event
	}

	res := &notificationservicev1.Delivery{
		Id:         del.ID,
		TemplateId: del.TemplateID,
		Channel:    notificationservicev1.DeliveryChannel(notificationservicev1.DeliveryChannel_value[string(del.Channel)]),
		Status:     notificationservicev1.DeliveryStatus(notificationservicev1.DeliveryStatus_value[string(del.Status)]),
		Recipient:  &notificationservicev1.Delivery_Recipient{},
		Message:    &notificationservicev1.Delivery_Message{},
		Variables:  variables,
		Metadata:   metadata,
		Attempts:   uint32(del.Attempts), //nolint:gosec // attempts is guaranteed to be within uint32 range
		Scheduled:  timestamppb.New(del.Scheduled),
		Updated:    timestamppb.New(del.Updated),
		Created:    timestamppb.New(del.Created),
		Events:     events,
	}

	switch {
	case del.Recipient.Email != nil:
		res.Recipient.Target = &notificationservicev1.Delivery_Recipient_Email_{
			Email: &notificationservicev1.Delivery_Recipient_Email{
				ToEmail: del.Recipient.Email.ToEmail,
			},
		}
		res.Message.Payload = &notificationservicev1.Delivery_Message_Email_{
			Email: &notificationservicev1.Delivery_Message_Email{
				FromEmail: del.Message.Email.FromEmail,
				FromName:  del.Message.Email.FromName,
				Subject:   del.Message.Email.Subject,
				HtmlBody:  del.Message.Email.HTMLBody,
				TextBody:  del.Message.Email.TextBody,
			},
		}

	case del.Recipient.Telegram != nil:
		res.Recipient.Target = &notificationservicev1.Delivery_Recipient_Telegram_{
			Telegram: &notificationservicev1.Delivery_Recipient_Telegram{
				ChatId: del.Recipient.Telegram.ChatID,
			},
		}
		res.Message.Payload = &notificationservicev1.Delivery_Message_Telegram_{
			Telegram: &notificationservicev1.Delivery_Message_Telegram{
				ParseMode:   del.Message.Telegram.ParseMode,
				MessageText: del.Message.Telegram.MessageText,
			},
		}

	default:
		return nil, errors.New("unsupported delivery recipient")
	}

	return res, nil
}

func (a *Adapter) mapDeliveryEvent(
	event *domain.DeliveryEvent,
) (*notificationservicev1.Delivery_Event, error) {
	details, err := structpb.NewStruct(event.Details)
	if err != nil {
		return nil, fmt.Errorf("map variables: %w", err)
	}

	res := &notificationservicev1.Delivery_Event{
		Id:         event.ID,
		DeliveryId: event.DeliveryID,
		Action:     notificationservicev1.DeliveryAction(notificationservicev1.DeliveryAction_value[string(event.Action)]),
		Details:    details,
		Created:    timestamppb.New(event.Created),
	}

	return res, nil
}
