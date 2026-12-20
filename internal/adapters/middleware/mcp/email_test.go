/*
 * Copyright 2026 Holger de Carne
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

func (f *fakeEmailProvider) GetEmailAttachment(ctx context.Context, emailID, attachmentID string) (*domain.NamedEmailAttachment, []byte, error) {
	return nil, nil, domain.ErrEntityNotFound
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
