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

package demo

import (
	"context"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/tdrn-org/pim-mcp/internal/domain"
)

func TestSearchEmailsByCategory(t *testing.T) {
	provider := &Provider{}
	category := "RED"
	emails, err := provider.SearchEmails(context.Background(), domain.EmailFilter{Category: &category})
	require.NoError(t, err)
	require.Len(t, emails, 1)
	require.True(t, slices.Contains(emails[0].Categories, "Red"))
}

func TestSearchEmailsUnknownCategory(t *testing.T) {
	provider := &Provider{}
	category := "Judy"
	emails, err := provider.SearchEmails(context.Background(), domain.EmailFilter{Category: &category})
	require.NoError(t, err)
	require.Empty(t, emails)
}

func TestSearchEmailsEmptyCategoryIsIgnored(t *testing.T) {
	provider := &Provider{}
	allEmails, err := provider.SearchEmails(context.Background(), domain.EmailFilter{})
	require.NoError(t, err)
	emptyCategory := ""
	filteredEmails, err := provider.SearchEmails(context.Background(), domain.EmailFilter{Category: &emptyCategory})
	require.NoError(t, err)
	require.Len(t, filteredEmails, len(allEmails))
}

func TestGetEmailAttachment(t *testing.T) {
	provider := &Provider{}
	attachment, content, err := provider.GetEmailAttachment(context.Background(), "e3", "a3")
	require.NoError(t, err)
	require.Equal(t, "invoice-2026-0642.pdf", attachment.Name)
	require.Equal(t, "application/pdf", attachment.ContentType)
	require.NotEmpty(t, content)
}

func TestGetEmailAttachmentNotFound(t *testing.T) {
	provider := &Provider{}
	_, _, err := provider.GetEmailAttachment(context.Background(), "e3", "unknown")
	require.ErrorIs(t, err, domain.ErrEntityNotFound)
	_, _, err = provider.GetEmailAttachment(context.Background(), "unknown", "a3")
	require.ErrorIs(t, err, domain.ErrEntityNotFound)
}
