/*
 * Copyright (c) 2026-2027 Holger de Carne
 * SPDX-License-Identifier: Apache-2.0
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *     http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package mcp

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/tdrn-org/pim-mcp/internal/domain"
)

func addEmailTools(server *mcp.Server, caps domain.ProviderCapabilities, provider domain.EmailProvider) {
	addSearchEmailsTool(server, provider)
	addGetEmailTool(server, provider)
	addGetEmailAttachmentTool(server, provider)
	if caps.AccessMode == domain.ReadWrite {
		if writeProvider, ok := provider.(domain.EmailWriteProvider); ok {
			addUpdateEmailTool(server, writeProvider)
		}
	}
}

func addSearchEmailsTool(server *mcp.Server, provider domain.EmailProvider) {
	tool := &mcp.Tool{
		Name:        "searchEmails",
		Description: "Searches for emails using the given search parameters. An email summary including the email ID is returned for every found email. The email ID can be used to get the full email details (getEmail).",
	}
	handler := func(ctx context.Context, req *mcp.CallToolRequest, params *SearchEmailsParams) (*mcp.CallToolResult, any, error) {
		filter := domain.EmailFilter{
			StandardFilter: domain.StandardFilter{
				Query: params.Query,
				Limit: params.Limit,
			},
			UnreadOnly: params.UnreadOnly,
			Folder:     params.Folder,
			Since:      params.Since,
			Category:   params.Category,
		}
		emails, err := provider.SearchEmails(ctx, filter)
		if err != nil {
			return nil, nil, err
		}
		return nil, toEmailSummaryOutputs(emails), nil
	}
	mcp.AddTool(server, tool, handler)
}

func addGetEmailTool(server *mcp.Server, provider domain.EmailProvider) {
	tool := &mcp.Tool{
		Name:        "getEmail",
		Description: "Gets the full email details for the given ID",
	}
	handler := func(ctx context.Context, req *mcp.CallToolRequest, params *GetEmailParams) (*mcp.CallToolResult, any, error) {
		email, err := provider.GetEmail(ctx, params.ID)
		if err != nil {
			return nil, nil, err
		}
		return nil, toEmailOutput(email), nil
	}
	mcp.AddTool(server, tool, handler)
}

type SearchEmailsParams struct {
	Query      *string    `json:"query,omitempty"       jsonschema:"Term to search for. All email attributes (Subject, Body, From Name, From Address, To Names, To Addresses) are matched against this term (substring match). As soon as one attribute matches, the email is included in the result."`
	Limit      *int       `json:"limit,omitempty"       jsonschema:"The maximum number of emails to return. If no limit is given a provider specific one applies."`
	UnreadOnly bool       `json:"unread_only,omitempty" jsonschema:"If true only unread emails are returned. Defaults to false."`
	Folder     *string    `json:"folder,omitempty"      jsonschema:"The folder to search in. Defaults to 'inbox'."`
	Since      *time.Time `json:"since,omitempty"       jsonschema:"Only return emails received at or after this time. Use RFC3339 format (e.g. 2026-06-07T00:00:00Z). Defaults to 30 days ago."`
	Category   *string    `json:"category,omitempty"    jsonschema:"Only return emails carrying this category (case-insensitive exact match)."`
}

type GetEmailParams struct {
	ID string `json:"id" jsonschema:"ID of the email to return."`
}

type GetEmailAttachmentParams struct {
	EmailID      string `json:"email_id"      jsonschema:"ID of the email the attachment belongs to."`
	AttachmentID string `json:"attachment_id" jsonschema:"ID of the attachment (see getEmail output)."`
}

type EmailAttachmentContentOutput struct {
	EmailAttachmentOutput
	Size int `json:"size" jsonschema:"The size of the attachment content in bytes."`
}

type SearchEmailOutput struct {
	Emails []*EmailSummaryOutput `json:"emails"`
}

type EmailSummaryOutput struct {
	ID         string                    `json:"id" jsonschema:"ID of the email."`
	Subject    string                    `json:"subject" jsonschema:"The subject of the email"`
	From       NamedEmailAddressOutput   `json:"from" jsonschema:"The sender address of the email"`
	To         []NamedEmailAddressOutput `json:"tos" jsonschema:"The TO: receiver addresses of the email"`
	CC         []NamedEmailAddressOutput `json:"ccs" jsonschema:"The CC: receiver addresses of the email"`
	Folder     string                    `json:"folder" jsonschema:"The parent folder ID of the email."`
	ReceivedAt time.Time                 `json:"received_at" jsonschema:"The receive time of the email (RFC3339 format)."`
	SentAt     time.Time                 `json:"sent_at" jsonschema:"The sent time of the email (RFC3339 format)."`
	IsRead     bool                      `json:"is_read" jsonschema:"The read status of the email"`
	Categories []string                  `json:"categories" jsonschema:"The categories assigned to the email"`
}

type EmailOutput struct {
	ID          string                    `json:"id" jsonschema:"ID of the email."`
	Subject     string                    `json:"subject" jsonschema:"The subject of the email"`
	Body        string                    `json:"body" jsonschema:"The body of the email"`
	From        NamedEmailAddressOutput   `json:"from" jsonschema:"The sender address of the email"`
	To          []NamedEmailAddressOutput `json:"tos" jsonschema:"The TO: receiver addresses of the email"`
	CC          []NamedEmailAddressOutput `json:"ccs" jsonschema:"The CC: receiver addresses of the email"`
	Folder      string                    `json:"folder" jsonschema:"The parent folder ID of the email."`
	ReceivedAt  time.Time                 `json:"received_at" jsonschema:"The receive time of the email (RFC3339 format)."`
	SentAt      time.Time                 `json:"sent_at" jsonschema:"The sent time of the email (RFC3339 format)."`
	IsRead      bool                      `json:"is_read" jsonschema:"The read status of the email"`
	ThreadID    string                    `json:"thread_id" jsonschema:"The thread ID of the email"`
	Categories  []string                  `json:"categories" jsonschema:"The categories assigned to the email"`
	Attachments []EmailAttachmentOutput   `json:"attachments" jsonschema:"The attachments of the email"`
}

func toEmailSummaryOutputs(emails []*domain.Email) *SearchEmailOutput {
	outputs := make([]*EmailSummaryOutput, 0, len(emails))
	for _, email := range emails {
		output := &EmailSummaryOutput{
			ID:         email.ID,
			Subject:    email.Subject,
			From:       toNamedEmailAddressOutput(email.From),
			To:         toNamedEmailAddressOutputs(email.To),
			CC:         toNamedEmailAddressOutputs(email.CC),
			Folder:     email.Folder,
			ReceivedAt: email.ReceivedAt,
			SentAt:     email.SentAt,
			IsRead:     email.IsRead,
			Categories: email.Categories,
		}
		outputs = append(outputs, output)
	}
	return &SearchEmailOutput{Emails: outputs}
}

func toEmailOutput(email *domain.Email) *EmailOutput {
	output := &EmailOutput{
		ID:          email.ID,
		Subject:     email.Subject,
		Body:        email.Body,
		From:        toNamedEmailAddressOutput(email.From),
		To:          toNamedEmailAddressOutputs(email.To),
		CC:          toNamedEmailAddressOutputs(email.CC),
		Folder:      email.Folder,
		ReceivedAt:  email.ReceivedAt,
		SentAt:      email.SentAt,
		IsRead:      email.IsRead,
		ThreadID:    email.ThreadID,
		Categories:  email.Categories,
		Attachments: toEmailAttachmentOutputs(email.Attachments),
	}
	return output
}

func addGetEmailAttachmentTool(server *mcp.Server, provider domain.EmailProvider) {
	tool := &mcp.Tool{
		Name:        "getEmailAttachment",
		Description: "Gets an email attachment including its content. Image attachments are returned as image content, other attachments as embedded resource.",
	}
	handler := func(ctx context.Context, req *mcp.CallToolRequest, params *GetEmailAttachmentParams) (*mcp.CallToolResult, any, error) {
		attachment, content, err := provider.GetEmailAttachment(ctx, params.EmailID, params.AttachmentID)
		if err != nil {
			return nil, nil, err
		}
		contentType := attachment.ContentType
		if contentType == "" {
			contentType = "application/octet-stream"
		}
		output := &EmailAttachmentContentOutput{
			EmailAttachmentOutput: EmailAttachmentOutput{
				ID:          attachment.ID,
				Name:        attachment.Name,
				ContentType: contentType,
			},
			Size: len(content),
		}
		result := &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{
					Text: fmt.Sprintf("Email attachment %q (%s, %d bytes)", attachment.Name, contentType, len(content)),
				},
			},
		}
		if strings.HasPrefix(contentType, "image/") {
			result.Content = append(result.Content, &mcp.ImageContent{Data: content, MIMEType: contentType})
		} else {
			result.Content = append(result.Content, &mcp.EmbeddedResource{
				Resource: &mcp.ResourceContents{
					URI:      fmt.Sprintf("pim-mcp://email-attachment/%s/%s/%s", url.PathEscape(params.EmailID), url.PathEscape(params.AttachmentID), url.PathEscape(attachment.Name)),
					MIMEType: contentType,
					Blob:     content,
				},
			})
		}
		return result, output, nil
	}
	mcp.AddTool(server, tool, handler)
}

func addUpdateEmailTool(server *mcp.Server, provider domain.EmailWriteProvider) {
	tool := &mcp.Tool{
		Name:        "updateEmail",
		Description: "Marks an email as read (or unread). Per safety policy, only the IsRead flag can be modified. Requires write access (access_mode = read_write).",
	}
	handler := func(ctx context.Context, req *mcp.CallToolRequest, params *UpdateEmailParams) (*mcp.CallToolResult, any, error) {
		isRead := true
		if params.IsRead != nil {
			isRead = *params.IsRead
		}
		update := domain.EmailUpdate{
			IsRead: &isRead,
		}
		email, err := provider.UpdateEmail(ctx, params.ID, update)
		if err != nil {
			return nil, nil, err
		}
		return nil, toEmailOutput(email), nil
	}
	mcp.AddTool(server, tool, handler)
}

type UpdateEmailParams struct {
	ID     string `json:"id"                 jsonschema:"ID of the email to update."`
	IsRead *bool  `json:"is_read,omitempty"  jsonschema:"The read status to set. Defaults to true (mark as read)."`
}
