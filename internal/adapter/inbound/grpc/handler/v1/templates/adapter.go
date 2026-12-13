// Copyright (c) 2026 Microcore (https://microcore.dev)
// Licensed under the MIT License. See LICENSE file for details.

package templates

import (
	"context"
	"fmt"
	"log/slog"

	auditclient "go.microcore.dev/audit-sdk/client"
	notificationservicev1 "go.microcore.dev/notification-contract/gen/microcore/notification/service/v1"
	"go.microcore.dev/notification-service/pkg/domain"
	"go.microcore.dev/notification-service/pkg/port/inbound/templates"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type (
	// AdapterConfig provides templates GRPC adapter handler configuration.
	AdapterConfig struct {
		Logger      *slog.Logger
		Service     templates.Templates
		AuditClient auditclient.Client
	}

	// Adapter implements the gRPC TemplatesServiceServer and delegates requests to
	// the templates usecase service.
	Adapter struct {
		notificationservicev1.UnimplementedTemplatesServiceServer
		logger      *slog.Logger
		service     templates.Templates
		auditClient auditclient.Client
	}
)

// NewAdapter returns a new gRPC templates adapter.
func NewAdapter(config *AdapterConfig) notificationservicev1.TemplatesServiceServer {
	return &Adapter{
		logger:      config.Logger,
		service:     config.Service,
		auditClient: config.AuditClient,
	}
}

// CreateFolder handles gRPC create-folder requests and forwards them to the
// templates service.
func (a *Adapter) CreateFolder(
	ctx context.Context,
	req *notificationservicev1.CreateFolderRequest,
) (*notificationservicev1.CreateFolderResponse, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"name":        req.GetName(),
		"description": req.GetDescription(),
		"is_system":   req.GetIsSystem(),
	}

	if req.ParentId != nil {
		auditmd["parent_id"] = req.GetParentId()
	}

	// Create folder
	result, err := a.service.CreateFolder(
		ctx,
		templates.CreateFolderData{
			Name:        req.GetName(),
			ParentID:    req.ParentId,
			Description: req.GetDescription(),
			IsSystem:    req.GetIsSystem(),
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

		return nil, fmt.Errorf("create folder: %w", err)
	}

	a.auditClient.Log(
		ctx,
		&auditclient.WriteData{
			Operation: nil,
			Actor:     nil,
			Metadata:  auditmd,
			Status:    auditclient.StatusSuccess,
			Result: map[string]any{
				"id": result.ID,
			},
		},
	)

	return &notificationservicev1.CreateFolderResponse{
		Folder: &notificationservicev1.Folder{
			Id:          result.ID,
			Name:        result.Name,
			ParentId:    result.ParentID,
			Description: result.Description,
			IsSystem:    result.IsSystem,
			Updated:     timestamppb.New(result.Updated),
			Created:     timestamppb.New(result.Created),
		},
	}, nil
}

// SearchFolders handles gRPC folder search requests and returns folders from
// the templates service.
func (a *Adapter) SearchFolders(
	ctx context.Context,
	req *notificationservicev1.SearchFoldersRequest,
) (*notificationservicev1.SearchFoldersResponse, error) {
	// Serach folders
	results, err := a.service.SearchFolders(
		ctx,
		templates.SearchFoldersData{
			ID:       req.GetId(),
			Name:     req.GetName(),
			ParentID: req.ParentId,
			IsSystem: req.IsSystem,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("search folders: %w", err)
	}

	// Make res
	response := make([]*notificationservicev1.Folder, len(results.Folders))
	for i, folder := range results.Folders {
		response[i] = &notificationservicev1.Folder{
			Id:          folder.ID,
			Name:        folder.Name,
			ParentId:    folder.ParentID,
			Description: folder.Description,
			IsSystem:    folder.IsSystem,
			Updated:     timestamppb.New(folder.Updated),
			Created:     timestamppb.New(folder.Created),
		}
	}

	return &notificationservicev1.SearchFoldersResponse{
		Folders: response,
	}, nil
}

// UpdateFolder handles gRPC folder update requests and forwards updates to
// the templates service.
func (a *Adapter) UpdateFolder(
	ctx context.Context,
	req *notificationservicev1.UpdateFolderRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"id": req.GetId(),
	}

	var data templates.UpdateFolderData

	if req.GetData() != nil {
		data.Name = req.GetData().Name
		data.ParentID = req.GetData().ParentId
		data.Description = req.GetData().Description
		data.IsSystem = req.GetData().IsSystem
	}

	if data.Name != nil {
		auditmd["new_name"] = *data.Name
	}

	if data.ParentID != nil {
		auditmd["new_parent_id"] = *data.ParentID
	}

	if data.Description != nil {
		auditmd["new_description"] = *data.Description
	}

	if data.IsSystem != nil {
		auditmd["new_is_system"] = *data.IsSystem
	}

	// Update folder
	if err := a.service.UpdateFolder(
		ctx,
		req.GetId(),
		data,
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

		return nil, fmt.Errorf("update folder: %w", err)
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

	return &emptypb.Empty{}, nil
}

// DeleteFolder handles gRPC folder deletion requests and invokes the
// templates service to remove a folder.
func (a *Adapter) DeleteFolder(
	ctx context.Context,
	req *notificationservicev1.DeleteFolderRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"id": req.GetId(),
	}

	// Delete folder
	if err := a.service.DeleteFolder(
		ctx,
		req.GetId(),
		req.GetRecursive(),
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

		return nil, fmt.Errorf("delete folder: %w", err)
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

	return &emptypb.Empty{}, nil
}

// CreateTemplate handles gRPC create-template requests and forwards them to
// the templates service.
func (a *Adapter) CreateTemplate(
	ctx context.Context,
	req *notificationservicev1.CreateTemplateRequest,
) (*notificationservicev1.CreateTemplateResponse, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"id":          req.GetId(),
		"name":        req.GetName(),
		"description": req.GetDescription(),
		"is_system":   req.GetIsSystem(),
	}

	if req.FolderId != nil {
		auditmd["folder_id"] = req.GetFolderId()
	}

	// Create template
	template, err := a.service.CreateTemplate(
		ctx,
		templates.CreateTemplateData{
			ID:          req.GetId(),
			Name:        req.GetName(),
			FolderID:    req.FolderId,
			Description: req.GetDescription(),
			IsSystem:    req.GetIsSystem(),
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

		return nil, fmt.Errorf("create template: %w", err)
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

	return &notificationservicev1.CreateTemplateResponse{
		Template: a.mapTemplate(template),
	}, nil
}

// SearchTemplates handles gRPC template search requests and returns templates
// from the templates service.
func (a *Adapter) SearchTemplates(
	ctx context.Context,
	req *notificationservicev1.SearchTemplatesRequest,
) (*notificationservicev1.SearchTemplatesResponse, error) {
	// Serach templates
	results, err := a.service.SearchTemplates(
		ctx,
		templates.SearchTemplatesData{
			ID:       req.GetId(),
			Name:     req.GetName(),
			FolderID: req.FolderId,
			IsSystem: req.IsSystem,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("search templates: %w", err)
	}

	// Make res
	tpl := make([]*notificationservicev1.Template, len(results.Templates))
	for i := range results.Templates {
		tpl[i] = a.mapTemplate(&results.Templates[i])
	}

	return &notificationservicev1.SearchTemplatesResponse{
		Templates: tpl,
	}, nil
}

// GetTemplate handles gRPC get-template requests and returns a template from
// the templates service.
func (a *Adapter) GetTemplate(
	ctx context.Context,
	req *notificationservicev1.GetTemplateRequest,
) (*notificationservicev1.GetTemplateResponse, error) {
	// Get template
	template, err := a.service.GetTemplate(ctx, req.GetId())
	if err != nil {
		return nil, fmt.Errorf("get template: %w", err)
	}

	return &notificationservicev1.GetTemplateResponse{
		Template: a.mapTemplate(template),
	}, nil
}

// UpdateTemplate handles gRPC template update requests and forwards updates to
// the templates service.
func (a *Adapter) UpdateTemplate(
	ctx context.Context,
	req *notificationservicev1.UpdateTemplateRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"id": req.GetId(),
	}

	var data templates.UpdateTemplateData

	if req.GetData() != nil {
		data.ID = req.GetData().Id
		data.Name = req.GetData().Name
		data.FolderID = req.GetData().FolderId
		data.Description = req.GetData().Description
		data.IsSystem = req.GetData().IsSystem
	}

	if data.ID != nil {
		auditmd["new_id"] = *data.ID
	}

	if data.Name != nil {
		auditmd["new_name"] = *data.Name
	}

	if data.FolderID != nil {
		auditmd["new_folder_id"] = *data.FolderID
	}

	if data.Description != nil {
		auditmd["new_description"] = *data.Description
	}

	if data.IsSystem != nil {
		auditmd["new_is_system"] = *data.IsSystem
	}

	// Update template
	if err := a.service.UpdateTemplate(
		ctx,
		req.GetId(),
		data,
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

		return nil, fmt.Errorf("update template: %w", err)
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

	return &emptypb.Empty{}, nil
}

// DeleteTemplate handles gRPC template deletion requests and invokes the
// templates service to remove a template.
func (a *Adapter) DeleteTemplate(
	ctx context.Context,
	req *notificationservicev1.DeleteTemplateRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"id": req.GetId(),
	}

	// Delete template
	if err := a.service.DeleteTemplate(
		ctx,
		req.GetId(),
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

		return nil, fmt.Errorf("delete template: %w", err)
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

	return &emptypb.Empty{}, nil
}

// CreateEmailTemplate handles gRPC create-email-template requests and
// forwards them to the templates service.
func (a *Adapter) CreateEmailTemplate(
	ctx context.Context,
	req *notificationservicev1.CreateEmailTemplateRequest,
) (*notificationservicev1.CreateEmailTemplateResponse, error) {
	data := templates.CreateEmailTemplateData{
		TemplateID: req.GetTemplateId(),
	}

	if req.GetData() != nil {
		data.FromEmail = req.GetData().GetFromEmail()
		data.FromName = req.GetData().GetFromEmail()
		data.Subject = req.GetData().GetSubject()
		data.HTMLBody = req.GetData().GetHtmlBody()
		data.TextBody = req.GetData().GetTextBody()
	}

	// Create audit metadata
	auditmd := map[string]any{
		"template_id": data.TemplateID,
		"from_email":  data.FromEmail,
		"from_name":   data.FromName,
		"subject":     data.Subject,
		"html_body":   data.HTMLBody,
		"text_body":   data.TextBody,
	}

	// Create email template
	template, err := a.service.CreateEmailTemplate(
		ctx,
		data,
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

		return nil, fmt.Errorf("create email template: %w", err)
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

	return &notificationservicev1.CreateEmailTemplateResponse{
		Template: a.mapEmailTemplate(template),
	}, nil
}

// GetEmailTemplate handles gRPC get-email-template requests and returns an
// email template from the templates service.
func (a *Adapter) GetEmailTemplate(
	ctx context.Context,
	req *notificationservicev1.GetEmailTemplateRequest,
) (*notificationservicev1.GetEmailTemplateResponse, error) {
	// Get email template
	template, err := a.service.GetEmailTemplate(ctx, req.GetTemplateId())
	if err != nil {
		return nil, fmt.Errorf("get email template: %w", err)
	}

	return &notificationservicev1.GetEmailTemplateResponse{
		Template: a.mapEmailTemplate(template),
	}, nil
}

// UpdateEmailTemplate handles gRPC email-template update requests and
// forwards updates to the templates service.
func (a *Adapter) UpdateEmailTemplate(
	ctx context.Context,
	req *notificationservicev1.UpdateEmailTemplateRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"template_id": req.GetTemplateId(),
	}

	var data templates.UpdateEmailTemplateData

	if req.GetData() != nil {
		data.FromEmail = req.GetData().FromEmail
		data.FromName = req.GetData().FromName
		data.Subject = req.GetData().Subject
		data.HTMLBody = req.GetData().HtmlBody
		data.TextBody = req.GetData().TextBody
	}

	if data.FromEmail != nil {
		auditmd["from_email"] = *data.FromEmail
	}

	if data.FromName != nil {
		auditmd["from_name"] = *data.FromName
	}

	if data.Subject != nil {
		auditmd["from_subject"] = *data.Subject
	}

	if data.HTMLBody != nil {
		auditmd["from_html_body"] = *data.HTMLBody
	}

	if data.TextBody != nil {
		auditmd["from_text_body"] = *data.TextBody
	}

	// Update email template
	if err := a.service.UpdateEmailTemplate(
		ctx,
		req.GetTemplateId(),
		data,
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

		return nil, fmt.Errorf("update email template: %w", err)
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

	return &emptypb.Empty{}, nil
}

// DeleteEmailTemplate handles gRPC email-template deletion requests and
// invokes the templates service to remove an email template.
func (a *Adapter) DeleteEmailTemplate(
	ctx context.Context,
	req *notificationservicev1.DeleteEmailTemplateRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"template_id": req.GetTemplateId(),
	}

	// Delete email template
	if err := a.service.DeleteEmailTemplate(
		ctx,
		req.GetTemplateId(),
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

		return nil, fmt.Errorf("delete email template: %w", err)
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

	return &emptypb.Empty{}, nil
}

// CreateTelegramTemplate handles gRPC create-telegram-template requests and
// forwards them to the templates service.
func (a *Adapter) CreateTelegramTemplate(
	ctx context.Context,
	req *notificationservicev1.CreateTelegramTemplateRequest,
) (*notificationservicev1.CreateTelegramTemplateResponse, error) {
	data := templates.CreateTelegramTemplateData{
		TemplateID: req.GetTemplateId(),
	}

	if req.GetData() != nil {
		data.ParseMode = req.GetData().GetParseMode()
		data.MessageText = req.GetData().GetMessageText()
	}

	// Create audit metadata
	auditmd := map[string]any{
		"template_id":  data.TemplateID,
		"parse_mode":   data.ParseMode,
		"message_text": data.MessageText,
	}

	// Create telegram template
	template, err := a.service.CreateTelegramTemplate(
		ctx,
		data,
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

		return nil, fmt.Errorf("create telegram template: %w", err)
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

	return &notificationservicev1.CreateTelegramTemplateResponse{
		Template: a.mapTelegramTemplate(template),
	}, nil
}

// GetTelegramTemplate handles gRPC get-telegram-template requests and
// returns a telegram template from the templates service.
func (a *Adapter) GetTelegramTemplate(
	ctx context.Context,
	req *notificationservicev1.GetTelegramTemplateRequest,
) (*notificationservicev1.GetTelegramTemplateResponse, error) {
	// Get telegram template
	template, err := a.service.GetTelegramTemplate(ctx, req.GetTemplateId())
	if err != nil {
		return nil, fmt.Errorf("get telegram template: %w", err)
	}

	return &notificationservicev1.GetTelegramTemplateResponse{
		Template: a.mapTelegramTemplate(template),
	}, nil
}

// UpdateTelegramTemplate handles gRPC telegram-template update requests and
// forwards updates to the templates service.
func (a *Adapter) UpdateTelegramTemplate(
	ctx context.Context,
	req *notificationservicev1.UpdateTelegramTemplateRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"template_id": req.GetTemplateId(),
	}

	var data templates.UpdateTelegramTemplateData

	if req.GetData() != nil {
		data.ParseMode = req.GetData().ParseMode
		data.MessageText = req.GetData().MessageText
	}

	if data.ParseMode != nil {
		auditmd["parse_mode"] = *data.ParseMode
	}

	if data.MessageText != nil {
		auditmd["message_text"] = *data.MessageText
	}

	// Update telegram template
	if err := a.service.UpdateTelegramTemplate(
		ctx,
		req.GetTemplateId(),
		data,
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

		return nil, fmt.Errorf("update telegram template: %w", err)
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

	return &emptypb.Empty{}, nil
}

// DeleteTelegramTemplate handles gRPC telegram-template deletion requests and
// invokes the templates service to remove a telegram template.
func (a *Adapter) DeleteTelegramTemplate(
	ctx context.Context,
	req *notificationservicev1.DeleteTelegramTemplateRequest,
) (*emptypb.Empty, error) {
	// Create audit metadata
	auditmd := map[string]any{
		"template_id": req.GetTemplateId(),
	}

	// Delete telegram template
	if err := a.service.DeleteTelegramTemplate(
		ctx,
		req.GetTemplateId(),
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

		return nil, fmt.Errorf("delete telegram template: %w", err)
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

	return &emptypb.Empty{}, nil
}

// Helpers

func (a *Adapter) mapTemplate(
	template *domain.Template,
) *notificationservicev1.Template {
	if template == nil {
		return nil
	}

	return &notificationservicev1.Template{
		Id:          template.ID,
		Name:        template.Name,
		FolderId:    template.FolderID,
		Description: template.Description,
		IsSystem:    template.IsSystem,
		Channels: &notificationservicev1.Template_Channels{
			Email:    a.mapEmailTemplate(template.Channels.Email),
			Telegram: a.mapTelegramTemplate(template.Channels.Telegram),
		},
		Updated: timestamppb.New(template.Updated),
		Created: timestamppb.New(template.Created),
	}
}

func (a *Adapter) mapEmailTemplate(
	template *domain.EmailTemplate,
) *notificationservicev1.EmailTemplate {
	if template == nil {
		return nil
	}

	return &notificationservicev1.EmailTemplate{
		TemplateId: template.TemplateID,
		FromEmail:  template.FromEmail,
		FromName:   template.FromName,
		Subject:    template.Subject,
		HtmlBody:   template.HTMLBody,
		TextBody:   template.TextBody,
		Updated:    timestamppb.New(template.Updated),
		Created:    timestamppb.New(template.Created),
	}
}

func (a *Adapter) mapTelegramTemplate(
	template *domain.TelegramTemplate,
) *notificationservicev1.TelegramTemplate {
	if template == nil {
		return nil
	}

	return &notificationservicev1.TelegramTemplate{
		TemplateId:  template.TemplateID,
		ParseMode:   template.ParseMode,
		MessageText: template.MessageText,
		Updated:     timestamppb.New(template.Updated),
		Created:     timestamppb.New(template.Created),
	}
}
