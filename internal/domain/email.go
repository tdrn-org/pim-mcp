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

package domain

import (
	"context"
	"strings"
	"time"
)

type Email struct {
	ID          string
	Subject     string
	Body        string
	From        NamedEmailAddress
	To          []NamedEmailAddress
	CC          []NamedEmailAddress
	Folder      string
	ReceivedAt  time.Time
	SentAt      time.Time
	IsRead      bool
	ThreadID    string
	Categories  []string
	Attachments []NamedEmailAttachment
}

func (e *Email) String() string {
	buffer := &strings.Builder{}
	if !e.IsRead {
		buffer.WriteString("* ")
	}
	buffer.WriteString(e.From.Address.String())
	buffer.WriteRune(' ')
	buffer.WriteString(e.Subject)
	buffer.WriteRune(' ')
	buffer.WriteString(e.ReceivedAt.Format(time.DateTime))
	return buffer.String()
}

func (e *Email) Empty() bool {
	return e.ID == ""
}

type NamedEmailAttachment struct {
	ID          string
	Name        string
	ContentType string
}

func NewNamedEmailAttachment(id, name, contentType string) NamedEmailAttachment {
	return NamedEmailAttachment{
		ID:          id,
		Name:        name,
		ContentType: contentType,
	}
}

// EmailUpdate beschreibt, welche Felder einer Mail geändert werden sollen.
// Nur non-nil Felder werden angewandt (PATCH-Semantik).
// Aktuell nur IsRead — erweiterbar wie TaskUpdate.
type EmailUpdate struct {
	IsRead *bool // nil=don't touch; nur &true verwenden (Sicherheitsphilosophie)
}

type EmailProvider interface {
	SearchEmails(ctx context.Context, filter EmailFilter) ([]*Email, error)
	GetEmail(ctx context.Context, id string) (*Email, error)
	GetEmailAttachment(ctx context.Context, emailID, attachmentID string) (*NamedEmailAttachment, []byte, error)
}

type EmailWriteProvider interface {
	EmailProvider
	UpdateEmail(ctx context.Context, id string, update EmailUpdate) (*Email, error)
}

type EmailFilter struct {
	StandardFilter
	UnreadOnly bool
	Folder     *string
	Since      *time.Time
	Category   *string
}
