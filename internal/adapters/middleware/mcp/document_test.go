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
	"encoding/base64"
	"encoding/json"
	"slices"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"
	"github.com/tdrn-org/pim-mcp/internal/domain"
)

type fakeDMSProvider struct {
	uploads  []domain.DocumentCreate
	document []byte
	filename string
}

func (f *fakeDMSProvider) SearchDocuments(_ context.Context, _ domain.DocumentFilter) ([]*domain.DocumentSummary, error) {
	return nil, nil
}

func (f *fakeDMSProvider) GetDocument(_ context.Context, _ string) (*domain.Document, error) {
	return nil, domain.ErrEntityNotFound
}

func (f *fakeDMSProvider) DownloadDocument(_ context.Context, _ string) ([]byte, string, error) {
	if f.document == nil {
		return nil, "", domain.ErrEntityNotFound
	}
	return f.document, f.filename, nil
}

func (f *fakeDMSProvider) UploadDocument(_ context.Context, create domain.DocumentCreate) (*domain.DocumentSummary, error) {
	f.uploads = append(f.uploads, create)
	return &domain.DocumentSummary{ID: "d1", Title: create.Title}, nil
}

func newTestDocumentSession(t *testing.T, accessMode domain.AccessMode, provider domain.DocumentProvider) *mcp.ClientSession {
	t.Helper()
	server := mcp.NewServer(&mcp.Implementation{Name: "test", Version: "1.0"}, nil)
	addDocumentTools(server, domain.ProviderCapabilities{Documents: true, AccessMode: accessMode}, provider)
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

func TestUploadDocumentDecodesBase64Content(t *testing.T) {
	provider := &fakeDMSProvider{}
	clientSession := newTestDocumentSession(t, domain.ReadWrite, provider)
	content := []byte("%PDF-1.7\nbinary \x00\x01\x02 content")
	result, err := clientSession.CallTool(t.Context(), &mcp.CallToolParams{
		Name: "uploadDocument",
		Arguments: map[string]any{
			"title":         "Invoice 2026-0642",
			"document":      base64.StdEncoding.EncodeToString(content),
			"file_name":     "invoice-2026-0642.pdf",
			"tags":          []string{"Judy"},
			"correspondent": "CloudHost Billing",
			"document_type": "Invoice",
		},
	})
	require.NoError(t, err)
	require.False(t, result.IsError)
	require.Len(t, provider.uploads, 1)
	upload := provider.uploads[0]
	require.Equal(t, content, upload.Document)
	require.Equal(t, "invoice-2026-0642.pdf", upload.FileName)
	require.Equal(t, "Invoice 2026-0642", upload.Title)
	require.Equal(t, []string{"Judy"}, upload.Tags)
	require.NotNil(t, upload.Correspondent)
	require.Equal(t, "CloudHost Billing", *upload.Correspondent)
	require.NotNil(t, upload.DocumentType)
	require.Equal(t, "Invoice", *upload.DocumentType)
	outputBytes, err := json.Marshal(result.StructuredContent)
	require.NoError(t, err)
	var output DocumentSummaryOutput
	require.NoError(t, json.Unmarshal(outputBytes, &output))
	require.Equal(t, "d1", output.ID)
}

func TestUploadDocumentRejectsInvalidBase64(t *testing.T) {
	provider := &fakeDMSProvider{}
	clientSession := newTestDocumentSession(t, domain.ReadWrite, provider)
	result, err := clientSession.CallTool(t.Context(), &mcp.CallToolParams{
		Name: "uploadDocument",
		Arguments: map[string]any{
			"title":     "Invoice 2026-0642",
			"document":  "not-valid-base64!!!",
			"file_name": "invoice-2026-0642.pdf",
		},
	})
	require.NoError(t, err)
	require.True(t, result.IsError)
	require.Empty(t, provider.uploads)
}

func TestUploadDocumentRequiresWriteAccess(t *testing.T) {
	provider := &fakeDMSProvider{}
	clientSession := newTestDocumentSession(t, domain.ReadOnly, provider)
	tools, err := clientSession.ListTools(t.Context(), nil)
	require.NoError(t, err)
	names := make([]string, 0, len(tools.Tools))
	for _, tool := range tools.Tools {
		names = append(names, tool.Name)
	}
	require.Contains(t, names, "searchDocuments")
	require.Contains(t, names, "getDocument")
	require.Contains(t, names, "downloadDocument")
	require.False(t, slices.Contains(names, "uploadDocument"))
}

func TestDownloadDocumentReturnsEmbeddedResource(t *testing.T) {
	provider := &fakeDMSProvider{document: []byte("%PDF-1.7\nbinary \x00\x01\x02 content"), filename: "invoice.pdf"}
	clientSession := newTestDocumentSession(t, domain.ReadOnly, provider)
	result, err := clientSession.CallTool(t.Context(), &mcp.CallToolParams{
		Name:      "downloadDocument",
		Arguments: map[string]any{"id": "d1"},
	})
	require.NoError(t, err)
	require.False(t, result.IsError)
	outputBytes, err := json.Marshal(result.StructuredContent)
	require.NoError(t, err)
	var output DownloadDocumentOutput
	require.NoError(t, json.Unmarshal(outputBytes, &output))
	require.Equal(t, "invoice.pdf", output.Filename)
	require.Equal(t, len(provider.document), output.Size)
	var embedded *mcp.EmbeddedResource
	for _, content := range result.Content {
		if resource, ok := content.(*mcp.EmbeddedResource); ok {
			embedded = resource
		}
	}
	require.NotNil(t, embedded)
	require.Equal(t, "application/pdf", embedded.Resource.MIMEType)
	require.Equal(t, provider.document, embedded.Resource.Blob)
	require.Contains(t, embedded.Resource.URI, "invoice.pdf")
}

func TestDownloadDocumentReturnsImageContent(t *testing.T) {
	provider := &fakeDMSProvider{document: []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR"), filename: "scan.png"}
	clientSession := newTestDocumentSession(t, domain.ReadOnly, provider)
	result, err := clientSession.CallTool(t.Context(), &mcp.CallToolParams{
		Name:      "downloadDocument",
		Arguments: map[string]any{"id": "d1"},
	})
	require.NoError(t, err)
	require.False(t, result.IsError)
	var image *mcp.ImageContent
	for _, content := range result.Content {
		if img, ok := content.(*mcp.ImageContent); ok {
			image = img
		}
	}
	require.NotNil(t, image)
	require.Equal(t, "image/png", image.MIMEType)
	require.Equal(t, provider.document, image.Data)
}

func TestDownloadDocumentNotFound(t *testing.T) {
	provider := &fakeDMSProvider{}
	clientSession := newTestDocumentSession(t, domain.ReadOnly, provider)
	result, err := clientSession.CallTool(t.Context(), &mcp.CallToolParams{
		Name:      "downloadDocument",
		Arguments: map[string]any{"id": "missing"},
	})
	require.NoError(t, err)
	require.True(t, result.IsError)
}
