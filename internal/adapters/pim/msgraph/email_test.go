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
	"testing"
	"time"

	"github.com/tdrn-org/pim-mcp/internal/domain"
)

func TestEmailFilterRequestConfig(t *testing.T) {
	since := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	category := "Judy"
	tests := []struct {
		name           string
		filter         domain.EmailFilter
		expectedFilter string
	}{
		{"no filter", domain.EmailFilter{}, ""},
		{"unread only and category", domain.EmailFilter{UnreadOnly: true, Category: &category}, "(isRead eq false) and (categories/any(c:c eq 'Judy'))"},
		{"since and category", domain.EmailFilter{Since: &since, Category: &category}, "(receivedDateTime ge 2026-12-20T00:00:00Z) and (categories/any(c:c eq 'Judy'))"},
	}
	provider := &Provider{}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			requestConfig := provider.emailFilterRequestConfig(test.filter)
			actualFilter := ""
			if requestConfig.QueryParameters.Filter != nil {
				actualFilter = *requestConfig.QueryParameters.Filter
			}
			if actualFilter != test.expectedFilter {
				t.Fatalf("filter = %q, expected %q", actualFilter, test.expectedFilter)
			}
		})
	}
}

func TestEmailFilterParam(t *testing.T) {
	since := time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)
	category := "Judy"
	quotedCategory := "O'Neil"
	emptyCategory := ""
	tests := []struct {
		name           string
		filter         domain.EmailFilter
		expectedFilter string
	}{
		{"no filter", domain.EmailFilter{}, ""},
		{"unread only", domain.EmailFilter{UnreadOnly: true}, "(isRead eq false)"},
		{"since", domain.EmailFilter{Since: &since}, "(receivedDateTime ge 2026-12-20T00:00:00Z)"},
		{"category", domain.EmailFilter{Category: &category}, "(categories/any(c:c eq 'Judy'))"},
		{"empty category", domain.EmailFilter{Category: &emptyCategory}, ""},
		{"escaped category", domain.EmailFilter{Category: &quotedCategory}, "(categories/any(c:c eq 'O''Neil'))"},
		{
			"unread only, since and category",
			domain.EmailFilter{UnreadOnly: true, Since: &since, Category: &category},
			"(isRead eq false) and (receivedDateTime ge 2026-12-20T00:00:00Z) and (categories/any(c:c eq 'Judy'))",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			actualFilter := ""
			filterParam := emailFilterParam(test.filter)
			if filterParam != nil {
				actualFilter = *filterParam
			}
			if actualFilter != test.expectedFilter {
				t.Fatalf("filter = %q, expected %q", actualFilter, test.expectedFilter)
			}
		})
	}
}
