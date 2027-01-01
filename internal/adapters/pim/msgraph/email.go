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

package msgraph

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"time"

	msgraphsdkgo "github.com/microsoftgraph/msgraph-sdk-go"
	"github.com/microsoftgraph/msgraph-sdk-go/models"
	"github.com/microsoftgraph/msgraph-sdk-go/users"
	"github.com/tdrn-org/pim-mcp/internal/application"
	"github.com/tdrn-org/pim-mcp/internal/domain"
)

func (p *Provider) SearchEmails(ctx context.Context, filter domain.EmailFilter) ([]*domain.Email, error) {
	client, err := p.graphClient(ctx)
	if err != nil {
		return nil, err
	}
	responseItems := make([]models.Messageable, 0)
	if filter.Folder != nil && *filter.Folder != "" {
		responseItems, err = p.searchEmailsByFolder(ctx, client, filter)
	} else {
		requestConfig := p.emailFilterRequestConfig(filter)
		var response models.MessageCollectionResponseable
		response, err = client.Me().Messages().Get(ctx, requestConfig)
		if err == nil {
			responseItems = append(responseItems, response.GetValue()...)
		}
	}
	if err != nil {
		return nil, fmt.Errorf("search emails Graph API failure (cause: %w)", err)
	}
	emails := make([]*domain.Email, 0, len(responseItems))
	for _, responseItem := range responseItems {
		email := p.emailFromResponse(ctx, client, responseItem)
		if !email.Empty() {
			emails = append(emails, email)
		}
	}
	slices.SortFunc(emails, application.EmailSortFunc)
	return emails, nil
}

// searchEmailsByFolder searches all mail folders matching the filter's folder name.
//
// A folder name is not unique: a mailbox may hold several folders with the same
// display name (e.g. "Archiv" at the root and as a sub-folder of the inbox), and
// all of them are searched. See searchEmailsInMatchingFolders for details.
func (p *Provider) searchEmailsByFolder(ctx context.Context, client *msgraphsdkgo.GraphServiceClient, filter domain.EmailFilter) ([]models.Messageable, error) {
	return searchEmailsInMatchingFolders(ctx, &graphMailFolderClient{graph: client}, *filter.Folder, filter, p.logger)
}

func (p *Provider) GetEmail(ctx context.Context, id string) (*domain.Email, error) {
	client, err := p.graphClient(ctx)
	if err != nil {
		return nil, err
	}
	headers := newHeaders().WithDefaults().WithPreferTextContentType().Headers()
	requestConfig := &users.ItemMessagesMessageItemRequestBuilderGetRequestConfiguration{
		QueryParameters: &users.ItemMessagesMessageItemRequestBuilderGetQueryParameters{
			// Attachments are a navigation property and are only included in the
			// response when expanded. The nested select keeps contentBytes out of
			// the response — the metadata is all the email needs.
			Expand: []string{"attachments($select=id,name,contentType)"},
		},
		Headers: headers,
	}
	response, err := client.Me().Messages().ByMessageId(id).Get(ctx, requestConfig)
	if err != nil {
		return nil, fmt.Errorf("get email Graph API failure (cause: %w)", err)
	}
	email := p.emailFromResponse(ctx, client, response)
	return email, nil
}

func (p *Provider) GetEmailAttachment(ctx context.Context, emailID, attachmentID string) (*domain.NamedEmailAttachment, []byte, error) {
	client, err := p.graphClient(ctx)
	if err != nil {
		return nil, nil, err
	}
	headers := newHeaders().WithDefaults().Headers()
	requestConfig := &users.ItemMessagesItemAttachmentsAttachmentItemRequestBuilderGetRequestConfiguration{
		Headers: headers,
	}
	response, err := client.Me().Messages().ByMessageId(emailID).Attachments().ByAttachmentId(attachmentID).Get(ctx, requestConfig)
	if err != nil {
		return nil, nil, fmt.Errorf("get email attachment Graph API failure (cause: %w)", err)
	}
	fileAttachment, ok := response.(models.FileAttachmentable)
	if !ok {
		return nil, nil, fmt.Errorf("email attachment '%s' is not a file attachment", attachmentID)
	}
	attachment := domain.NewNamedEmailAttachment(ptrString(fileAttachment.GetId()), ptrString(fileAttachment.GetName()), ptrString(fileAttachment.GetContentType()))
	return &attachment, fileAttachment.GetContentBytes(), nil
}

func (p *Provider) UpdateEmail(ctx context.Context, id string, update domain.EmailUpdate) (*domain.Email, error) {
	requestBuilder := mailRequestBuilder{Request: models.NewMessage()}
	request := requestBuilder.
		IsRead(update.IsRead).
		Request
	client, err := p.graphClient(ctx)
	if err != nil {
		return nil, err
	}
	response, err := client.Me().Messages().ByMessageId(id).Patch(ctx, request, nil)
	if err != nil {
		return nil, fmt.Errorf("update email Graph API failure (cause: %w)", err)
	}
	email := p.emailFromResponse(ctx, client, response)
	return email, nil
}

func (p *Provider) emailFromResponse(ctx context.Context, client *msgraphsdkgo.GraphServiceClient, model models.Messageable) *domain.Email {
	body := model.GetUniqueBody()
	if body == nil {
		body = model.GetBody()
	}
	content := ""
	if body != nil {
		content = *body.GetContent()
	}
	folder := ptrString(model.GetParentFolderId())
	if folder != "" {
		folderModel, err := client.Me().MailFolders().ByMailFolderId(folder).Get(ctx, nil)
		if err == nil {
			displayName := folderModel.GetDisplayName()
			if displayName != nil {
				folder = *displayName
			}
		} else {
			p.logger.Warn("failed to retrieve folder name", slog.Any("err", err))
		}
	}
	attachmentModels := model.GetAttachments()
	attachments := make([]domain.NamedEmailAttachment, 0, len(attachmentModels))
	for _, attachmentModel := range attachmentModels {
		fileAttacmentModel, ok := attachmentModel.(models.FileAttachmentable)
		if !ok {
			continue
		}
		id := ptrString(fileAttacmentModel.GetId())
		name := ptrString(fileAttacmentModel.GetName())
		contentType := ptrString(fileAttacmentModel.GetContentType())
		if id != "" && name != "" {
			attachments = append(attachments, domain.NewNamedEmailAttachment(id, name, contentType))
		}
	}
	return &domain.Email{
		ID:          ptrString(model.GetId()),
		Subject:     ptrString(model.GetSubject()),
		Body:        content,
		From:        p.addressFromResponse(model.GetFrom()),
		To:          p.addressesFromResponse(model.GetToRecipients()),
		CC:          p.addressesFromResponse(model.GetCcRecipients()),
		Folder:      folder,
		ReceivedAt:  ptrTime(model.GetReceivedDateTime()),
		SentAt:      ptrTime(model.GetSentDateTime()),
		IsRead:      ptrBool(model.GetIsRead(), true),
		ThreadID:    ptrString(model.GetConversationId()),
		Categories:  ptrStrings(model.GetCategories()),
		Attachments: attachments,
	}
}

func (p *Provider) addressesFromResponse(models []models.Recipientable) []domain.NamedEmailAddress {
	addresses := make([]domain.NamedEmailAddress, 0, len(models))
	for _, model := range models {
		addresses = append(addresses, p.addressFromResponse(model))
	}
	return addresses
}

func (p *Provider) addressFromResponse(model models.Recipientable) domain.NamedEmailAddress {
	emailAddress := model.GetEmailAddress()
	return domain.NewNamedEmailAddress(ptrString(emailAddress.GetAddress()), ptrString(emailAddress.GetName()))
}

func (p *Provider) emailFilterRequestConfig(filter domain.EmailFilter) *users.ItemMessagesRequestBuilderGetRequestConfiguration {
	search, limit := standardFilterPtr(filter.StandardFilter)
	headers := newHeaders().WithDefaults().WithPreferTextContentType().Headers()
	requestConfig := &users.ItemMessagesRequestBuilderGetRequestConfiguration{
		QueryParameters: &users.ItemMessagesRequestBuilderGetQueryParameters{
			Search: search,
			Filter: emailFilterParam(filter),
			Top:    limit,
			Count:  boolPtr(true),
		},
		Headers: headers,
	}
	return requestConfig
}

// emailFilterParam builds the Graph $filter expression for the given email
// filter. String values are escaped so that they can be safely embedded in the
// expression.
func emailFilterParam(filter domain.EmailFilter) *string {
	filterParts := make([]string, 0)
	if filter.UnreadOnly {
		filterParts = append(filterParts, "(isRead eq false)")
	}
	if filter.Since != nil && !filter.Since.IsZero() {
		formattedDate := filter.Since.UTC().Format(time.RFC3339)
		filterParts = append(filterParts, fmt.Sprintf("(receivedDateTime ge %s)", formattedDate))
	}
	if filter.Category != nil && *filter.Category != "" {
		category := strings.ReplaceAll(*filter.Category, "'", "''")
		filterParts = append(filterParts, fmt.Sprintf("(categories/any(c:c eq '%s'))", category))
	}
	if len(filterParts) == 0 {
		return nil
	}
	return stringPtr(strings.Join(filterParts, " and "))
}

type mailRequestBuilder struct {
	Request *models.Message
}

func (b *mailRequestBuilder) IsRead(isRead *bool) *mailRequestBuilder {
	if isRead != nil {
		b.Request.SetIsRead(isRead)
	}
	return b
}
