// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package delivery

import (
	"context"
	"fmt"
	"log/slog"

	auditclient "go.microcore.dev/audit-sdk/client"
	notificationservicev1 "go.microcore.dev/notification-contract/gen/microcore/notification/service/v1"
	"go.microcore.dev/notification-service/pkg/port/inbound/delivery"
)

type (
	// Delivery defines the interface for the delivery messaging handler adapter.
	Delivery interface {
		SendEmail(
			ctx context.Context,
			req *notificationservicev1.SendEmailRequest,
		) error

		SendTelegram(
			ctx context.Context,
			req *notificationservicev1.SendTelegramRequest,
		) error
	}

	// AdapterConfig provides delivery messaging adapter handler configuration.
	AdapterConfig struct {
		Logger      *slog.Logger
		Service     delivery.Delivery
		AuditClient auditclient.Client
	}

	// Adapter handles incoming messaging delivery requests and forwards them to
	// the delivery usecase service.
	Adapter struct {
		logger      *slog.Logger
		service     delivery.Delivery
		auditClient auditclient.Client
	}
)

// NewAdapter returns a new messaging delivery adapter.
func NewAdapter(config *AdapterConfig) *Adapter {
	return &Adapter{
		logger:      config.Logger,
		service:     config.Service,
		auditClient: config.AuditClient,
	}
}

// SendEmail handles incoming messaging email requests and forwards them to
// the delivery service.
func (a *Adapter) SendEmail(
	ctx context.Context,
	req *notificationservicev1.SendEmailRequest,
) error {
	// Create audit metadata
	auditmd := map[string]any{
		"id":          req.GetId(),
		"template_id": req.GetTemplateId(),
		"to_email":    req.GetToEmail(),
		"scheduled":   req.GetScheduled().String(),
	}

	if _, err := a.service.SendEmail(
		ctx,
		delivery.SendEmailData{
			ID:         req.GetId(),
			TemplateID: req.GetTemplateId(),
			ToEmail:    req.GetToEmail(),
			Variables:  req.GetVariables().AsMap(),
			Metadata:   req.GetMetadata().AsMap(),
			Scheduled:  req.GetScheduled().AsTime(),
			Source:     delivery.SendSourceMessaging,
		},
	); err != nil {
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

		return fmt.Errorf("send email: %w", err)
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

	return nil
}

// SendTelegram handles incoming messaging telegram requests and forwards them
// to the delivery service.
func (a *Adapter) SendTelegram(
	ctx context.Context,
	req *notificationservicev1.SendTelegramRequest,
) error {
	// Create audit metadata
	auditmd := map[string]any{
		"id":          req.GetId(),
		"template_id": req.GetTemplateId(),
		"chat_id":     req.GetChatId(),
		"scheduled":   req.GetScheduled().String(),
	}

	if _, err := a.service.SendTelegram(
		ctx,
		delivery.SendTelegramData{
			ID:         req.GetId(),
			TemplateID: req.GetTemplateId(),
			ChatID:     req.GetChatId(),
			Variables:  req.GetVariables().AsMap(),
			Metadata:   req.GetMetadata().AsMap(),
			Scheduled:  req.GetScheduled().AsTime(),
			Source:     delivery.SendSourceMessaging,
		},
	); err != nil {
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

		return fmt.Errorf("send telegram: %w", err)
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

	return nil
}
