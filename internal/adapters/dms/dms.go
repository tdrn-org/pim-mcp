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

package dms

import (
	"context"
	"net/url"
	"time"

	"github.com/tdrn-org/go-httpserver"
	"github.com/tdrn-org/pim-mcp/internal/domain"
)

// Provider is the DMS provider interface — analogous to pim.Provider.
// Each DMS adapter (paperlessngx, etc.) implements this.
type Provider interface {
	domain.Provider
	Mount(server *httpserver.Instance)
	LoginURL() *url.URL
	CheckCredentials(ctx context.Context, sessionID, credentials string) *CredentialInfo
	RefreshCredentials(ctx context.Context, sessionID, credentials string, refreshInterval time.Duration) string
}

// CredentialInfo reports whether stored credentials are still valid.
type CredentialInfo struct {
	Valid bool
}
