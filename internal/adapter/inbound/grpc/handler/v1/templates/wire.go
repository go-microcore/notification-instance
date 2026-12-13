//go:build wireinject

// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package templates

import (
	"log/slog"

	"github.com/google/wire"
	auditclient "go.microcore.dev/audit-sdk/client"
	notificationservicev1 "go.microcore.dev/notification-contract/gen/microcore/notification/service/v1"
	"go.microcore.dev/notification-service/pkg/port/inbound/templates"
	"go.microcore.dev/runtime/log"
)

type Options struct {
	AuditClient auditclient.Client
	Service     templates.Templates
}

func Init(opts *Options) (notificationservicev1.TemplatesServiceServer, error) {
	wire.Build(
		newLogger,
		newHandler,
	)
	return nil, nil
}

func newLogger() *slog.Logger {
	return log.New("adapter/inbound/grpc/handler/v1/templates")
}

func newHandler(
	opts *Options,
	logger *slog.Logger,
) notificationservicev1.TemplatesServiceServer {
	return NewAdapter(
		&AdapterConfig{
			Logger:      logger,
			Service:     opts.Service,
			AuditClient: opts.AuditClient,
		},
	)
}
