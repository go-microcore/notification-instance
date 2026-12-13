// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package server

import (
	"context"
	"fmt"
	"log/slog"

	authmsgmiddleware "go.microcore.dev/auth-sdk/messaging/middleware"
	controllerclientworker "go.microcore.dev/controller-sdk/client/worker"
	controllermsgmiddleware "go.microcore.dev/controller-sdk/messaging/middleware"
	notificationservicev1 "go.microcore.dev/notification-contract/gen/microcore/notification/service/v1"
	deliverymessaging "go.microcore.dev/notification-instance/internal/adapter/inbound/messaging/handler/v1/delivery"
	deliveryworker "go.microcore.dev/notification-service/pkg/port/inbound/delivery/worker"
	"go.microcore.dev/runtime/messaging"
	"go.microcore.dev/runtime/shutdown"
	grpcserver "go.microcore.dev/runtime/transport/grpc/server"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
)

type (
	// Server represents the notification server application.
	Server struct {
		Config         *Config
		Options        *Options
		Logger         *slog.Logger
		Controller     *Controller
		Transport      *Transport
		DeliveryWorker deliveryworker.Worker
	}

	// Controller wraps controller.
	Controller struct {
		Worker controllerclientworker.Worker
	}

	// Transport wraps the server transport components.
	Transport struct {
		GRPC      *GRPCTransport
		Messaging *MessagingTransport
	}

	// GRPCTransport wraps the gRPC transport configuration.
	GRPCTransport struct {
		ServerManager grpcserver.Manager
		HealthServer  *health.Server
		Handler       *GRPCTransportHandler
	}

	// GRPCTransportHandler wraps the gRPC handlers.
	GRPCTransportHandler struct {
		Templates notificationservicev1.TemplatesServiceServer
		Delivery  notificationservicev1.DeliveryServiceServer
	}

	// MessagingTransport wraps the messaging transport configuration.
	MessagingTransport struct {
		Manager    *MessagingTransportManager
		Handler    *MessagingTransportHandler
		Middleware *MessagingTransportMiddleware
	}

	// MessagingTransportManager wraps the messaging manager.
	MessagingTransportManager struct {
		Service messaging.Manager
	}

	// MessagingTransportHandler wraps the messaging handlers.
	MessagingTransportHandler struct {
		Delivery deliverymessaging.Delivery
	}

	// MessagingTransportMiddleware wraps the messaging middleware chain.
	MessagingTransportMiddleware struct {
		Auth       authmsgmiddleware.Middleware
		Controller controllermsgmiddleware.Middleware
	}

	// Options defines the primary options for the server.
	Options struct {
		Name    string
		Version string
	}
)

// Run executes the server application.
func (s *Server) Run(ctx context.Context) error {
	// Run the controller instance worker.
	// It registers the service instance with the Controller Service, maintains its heartbeat,
	// and automatically re-registers the instance if the Controller Service no longer has it.
	s.Controller.Worker.Run(ctx)

	// Run delivery workers
	go s.DeliveryWorker.RunProcessor(ctx)
	go s.DeliveryWorker.RunRecovery(ctx)

	// Setup grpc routing
	s.SetupGRPCRouting()

	// Setup messaging routing
	if err := s.SetupMessagingRouting(ctx); err != nil {
		return shutdown.NewExitReason(shutdown.ExitUnavailable, err)
	}

	// Up grpc server
	go s.Transport.GRPC.ServerManager.Up()

	// Set serving health status
	s.Transport.GRPC.HealthServer.SetServingStatus(
		"",
		healthpb.HealthCheckResponse_SERVING,
	)

	// Wait graceful shutdown
	code := shutdown.Wait()

	// Set not serving health status
	s.Transport.GRPC.HealthServer.SetServingStatus(
		"",
		healthpb.HealthCheckResponse_NOT_SERVING,
	)

	return shutdown.NewExitReason(code)
}

// SetupGRPCRouting registers all GRPC handlers for the server.
func (s *Server) SetupGRPCRouting() {
	// Templates service
	notificationservicev1.RegisterTemplatesServiceServer(
		s.Transport.GRPC.ServerManager.Core(),
		s.Transport.GRPC.Handler.Templates,
	)

	// Delivery service
	notificationservicev1.RegisterDeliveryServiceServer(
		s.Transport.GRPC.ServerManager.Core(),
		s.Transport.GRPC.Handler.Delivery,
	)
}

// SetupMessagingRouting initializes readers and subscriptions.
func (s *Server) SetupMessagingRouting(ctx context.Context) error {
	router, err := messaging.NewRouter(s.Options.Name)
	if err != nil {
		return fmt.Errorf("init messaging service router: %w", err)
	}

	router.WithMiddlewares(
		messaging.RecoveryMiddleware,
		messaging.LoggingMiddleware,
		messaging.ErrorsMiddleware,
		s.Transport.Messaging.Middleware.Controller.Handle,
		s.Transport.Messaging.Middleware.Auth.Handle,
	)

	if err := router.RegisterHandler(
		messaging.WithDescriptor(
			messaging.Descriptor{
				Namespace: "Delivery",
				Resource:  "Email",
				Action:    "Send",
			},
		),
		messaging.WithHandler(s.Transport.Messaging.Handler.Delivery.SendEmail),
	); err != nil {
		return fmt.Errorf("register email handler: %w", err)
	}

	if err := router.RegisterHandler(
		messaging.WithDescriptor(
			messaging.Descriptor{
				Namespace: "Delivery",
				Resource:  "Telegram",
				Action:    "Send",
			},
		),
		messaging.WithHandler(s.Transport.Messaging.Handler.Delivery.SendTelegram),
	); err != nil {
		return fmt.Errorf("register telegram handler: %w", err)
	}

	if err := s.Transport.Messaging.Manager.Service.Subscribe(
		ctx,
		router,
	); err != nil {
		return fmt.Errorf("init messaging service router subscribe: %w", err)
	}

	return nil
}
