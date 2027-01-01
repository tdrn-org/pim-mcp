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
	"encoding/json"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
	"github.com/tdrn-org/pim-mcp/internal/domain"
)

type fakeEmailProvider struct {
	searchFilter domain.EmailFilter
	emails       []*domain.Email
	attachment   *domain.NamedEmailAttachment
	content      []byte
}

func (f *fakeEmailProvider) SearchEmails(_ context.Context, filter domain.EmailFilter) ([]*domain.Email, error) {
	f.searchFilter = filter
	return f.emails, nil
}

func (f *fakeEmailProvider) GetEmail(_ context.Context, id string) (*domain.Email, error) {
	for _, email := range f.emails {
		if email.ID == id {
			return email, nil
		}
	}
	return nil, domain.ErrEntityNotFound
}

func (f *fakeEmailProvider) GetEmailAttachment(_ context.Context, emailID, attachmentID string) (*domain.NamedEmailAttachment, []byte, error) {
	if f.attachment == nil || f.attachment.ID != attachmentID {
		return nil, nil, domain.ErrEntityNotFound
	}
	return f.attachment, f.content, nil
}

func newTestEmailSession(t *testing.T, provider domain.EmailProvider) *mcp.ClientSession {
	t.Helper()
	server := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "1.0"}, nil)
	addEmailTools(server, domain.ProviderCapabilities{Email: true, AccessMode: domain.ReadOnly}, provider)
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	ctx := t.Context()
	serverSession, err := server.Connect(ctx, serverTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = serverSession.Close() })
	clientSession, err := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1.0"}, nil).Connect(ctx, clientTransport, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = clientSession.Close() })
	return clientSession
}

func TestSearchEmailsToolPassesCategoryAndReturnsCategories(t *testing.T) {
	provider := &fakeEmailProvider{
		emails: []*domain.Email{
			{
				ID:         "e1",
				Subject:    "Hello",
				From:       domain.NewNamedEmailAddress("alice@example.org", "Alice"),
				Categories: []string{"Judy"},
			},
		},
	}
	clientSession := newTestEmailSession(t, provider)
	result, err := clientSession.CallTool(t.Context(), &mcp.CallToolParams{
		Name:      "searchEmails",
		Arguments: map[string]any{"category": "judy"},
	})
	require.NoError(t, err)
	require.False(t, result.IsError)
	require.NotNil(t, provider.searchFilter.Category)
	require.Equal(t, "judy", *provider.searchFilter.Category)
	outputBytes, err := json.Marshal(result.StructuredContent)
	require.NoError(t, err)
	var output SearchEmailOutput
	require.NoError(t, json.Unmarshal(outputBytes, &output))
	require.Len(t, output.Emails, 1)
	require.Equal(t, []string{"Judy"}, output.Emails[0].Categories)
}

func TestGetEmailToolReturnsCategories(t *testing.T) {
	provider := &fakeEmailProvider{
		emails: []*domain.Email{
			{
				ID:         "e1",
				Subject:    "Hello",
				Body:       "Body",
				From:       domain.NewNamedEmailAddress("alice@example.org", "Alice"),
				Categories: []string{"Judy", "Work"},
			},
		},
	}
	clientSession := newTestEmailSession(t, provider)
	result, err := clientSession.CallTool(t.Context(), &mcp.CallToolParams{
		Name:      "getEmail",
		Arguments: map[string]any{"id": "e1"},
	})
	require.NoError(t, err)
	require.False(t, result.IsError)
	outputBytes, err := json.Marshal(result.StructuredContent)
	require.NoError(t, err)
	var output EmailOutput
	require.NoError(t, json.Unmarshal(outputBytes, &output))
	require.Equal(t, []string{"Judy", "Work"}, output.Categories)
}

func TestEmailOutputsDoNotShareCategorySlice(t *testing.T) {
	email := &domain.Email{ID: "e1", Categories: []string{"Judy"}}
	summary := toEmailSummaryOutputs([]*domain.Email{email})
	require.Equal(t, []string{"Judy"}, summary.Emails[0].Categories)
	output := toEmailOutput(email)
	require.Equal(t, []string{"Judy"}, output.Categories)
}

func TestGetEmailToolReturnsAttachments(t *testing.T) {
	provider := &fakeEmailProvider{
		emails: []*domain.Email{
			{
				ID:      "e1",
				Subject: "Winter Impression",
				Attachments: []domain.NamedEmailAttachment{
					domain.NewNamedEmailAttachment("a1", "IMG_8979.jpeg", "image/jpeg"),
				},
			},
		},
	}
	clientSession := newTestEmailSession(t, provider)
	result, err := clientSession.CallTool(t.Context(), &mcp.CallToolParams{
		Name:      "getEmail",
		Arguments: map[string]any{"id": "e1"},
	})
	require.NoError(t, err)
	require.False(t, result.IsError)
	outputBytes, err := json.Marshal(result.StructuredContent)
	require.NoError(t, err)
	var output EmailOutput
	require.NoError(t, json.Unmarshal(outputBytes, &output))
	require.Len(t, output.Attachments, 1)
	require.Equal(t, "a1", output.Attachments[0].ID)
	require.Equal(t, "IMG_8979.jpeg", output.Attachments[0].Name)
	require.Equal(t, "image/jpeg", output.Attachments[0].ContentType)
}

func TestGetEmailAttachmentToolReturnsImageContent(t *testing.T) {
	attachment := domain.NewNamedEmailAttachment("a1", "IMG_8979.jpeg", "image/jpeg")
	provider := &fakeEmailProvider{attachment: &attachment, content: []byte{0xff, 0xd8, 0xff, 0xe0}}
	clientSession := newTestEmailSession(t, provider)
	result, err := clientSession.CallTool(t.Context(), &mcp.CallToolParams{
		Name:      "getEmailAttachment",
		Arguments: map[string]any{"email_id": "e1", "attachment_id": "a1"},
	})
	require.NoError(t, err)
	require.False(t, result.IsError)
	outputBytes, err := json.Marshal(result.StructuredContent)
	require.NoError(t, err)
	var output EmailAttachmentContentOutput
	require.NoError(t, json.Unmarshal(outputBytes, &output))
	require.Equal(t, "a1", output.ID)
	require.Equal(t, "image/jpeg", output.ContentType)
	require.Equal(t, 4, output.Size)
	var text *mcp.TextContent
	var image *mcp.ImageContent
	for _, content := range result.Content {
		switch c := content.(type) {
		case *mcp.TextContent:
			text = c
		case *mcp.ImageContent:
			image = c
		}
	}
	require.NotNil(t, text)
	require.Contains(t, text.Text, "IMG_8979.jpeg")
	require.NotNil(t, image)
	require.Equal(t, "image/jpeg", image.MIMEType)
	require.Equal(t, provider.content, image.Data)
}

func TestGetEmailAttachmentToolReturnsEmbeddedResource(t *testing.T) {
	attachment := domain.NewNamedEmailAttachment("a1", "invoice.pdf", "application/pdf")
	provider := &fakeEmailProvider{attachment: &attachment, content: []byte("%PDF-1.7")}
	clientSession := newTestEmailSession(t, provider)
	result, err := clientSession.CallTool(t.Context(), &mcp.CallToolParams{
		Name:      "getEmailAttachment",
		Arguments: map[string]any{"email_id": "e1", "attachment_id": "a1"},
	})
	require.NoError(t, err)
	require.False(t, result.IsError)
	var embedded *mcp.EmbeddedResource
	for _, content := range result.Content {
		if resource, ok := content.(*mcp.EmbeddedResource); ok {
			embedded = resource
		}
	}
	require.NotNil(t, embedded)
	require.Equal(t, "application/pdf", embedded.Resource.MIMEType)
	require.Equal(t, provider.content, embedded.Resource.Blob)
	require.Contains(t, embedded.Resource.URI, "invoice.pdf")
}

func TestGetEmailAttachmentToolNotFound(t *testing.T) {
	provider := &fakeEmailProvider{}
	clientSession := newTestEmailSession(t, provider)
	result, err := clientSession.CallTool(t.Context(), &mcp.CallToolParams{
		Name:      "getEmailAttachment",
		Arguments: map[string]any{"email_id": "e1", "attachment_id": "missing"},
	})
	require.NoError(t, err)
	require.True(t, result.IsError)
}
