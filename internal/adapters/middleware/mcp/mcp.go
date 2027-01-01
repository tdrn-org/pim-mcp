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
	"log/slog"
	"net/http"
	"net/url"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/tdrn-org/pim-mcp/internal/adapters/middleware/auth"
	"github.com/tdrn-org/pim-mcp/internal/buildinfo"
	"github.com/tdrn-org/pim-mcp/internal/domain"
	"github.com/tdrn-org/pim-mcp/internal/session/model"
)

const Path string = "/mcp"

type Runtime interface {
	BaseURL() *url.URL
	Logger() *slog.Logger
	LookupSessionByAPIKey(ctx context.Context, apiKey string) (*model.Session, error)
}

func NewHandler(runtime Runtime, provider domain.Provider, dmsProvider domain.Provider) http.Handler {
	impl := &mcp.Implementation{
		Name:       buildinfo.Cmd(),
		Version:    buildinfo.Version(),
		WebsiteURL: runtime.BaseURL().String(),
	}
	options := &mcp.ServerOptions{
		Logger: runtime.Logger(),
	}
	server := mcp.NewServer(impl, options)

	// Receiving middleware: validate API key and inject session into context
	server.AddReceivingMiddleware(func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			methodLogger := runtime.Logger().With(slog.String("method", method))
			session := auth.SessionFromContext(ctx)
			if session != nil {
				methodLogger.Debug("mcp request with valid user session", slog.String("session_id", session.ID))
			} else {
				methodLogger.Warn("mcp request without user session")
			}
			result, err := next(ctx, method, req)
			if err != nil {
				methodLogger.Warn("mcp tool call failure", slog.Any("err", err))
			}
			return result, err
		}
	})

	capabilities := provider.Capabilities()
	if capabilities.Email {
		addEmailTools(server, capabilities, provider.(domain.EmailProvider))
	}
	if capabilities.Calendar {
		addCalendarTools(server, capabilities, provider.(domain.CalendarProvider))
	}
	if capabilities.Tasks {
		addTaskTools(server, capabilities, provider.(domain.TaskProvider))
	}
	if capabilities.Contacts {
		addContactTools(server, provider.(domain.ContactProvider))
	}

	// Register DMS tools if a DMS provider is configured
	if dmsProvider != nil {
		dmsCapabilities := dmsProvider.Capabilities()
		if dmsCapabilities.Documents {
			addDocumentTools(server, dmsCapabilities, dmsProvider.(domain.DocumentProvider))
		}
	}

	getServerFromRequest := func(r *http.Request) *mcp.Server {
		apiKey := r.Header.Get("X-API-Key")
		if apiKey != "" {
			session, err := runtime.LookupSessionByAPIKey(r.Context(), apiKey)
			if err == nil && session != nil {
				// Inject session into the request context so middleware and tools can access it
				ctx := auth.ContextWithSession(r.Context(), session)
				*r = *r.WithContext(ctx)
			}
		}
		return server
	}
	return mcp.NewStreamableHTTPHandler(getServerFromRequest, nil)
}
