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

// AccessMode steuert, ob der Agent Schreib-Operationen nutzen darf.
// ReadOnly = nur Search/Get. ReadWrite = zusätzlich einfache Schreib-Ops
// (createTask, updateTask, createEvent ohne Teilnehmer, markAsRead).
// Kein Delete, keine komplexen Operationen.
type AccessMode string

const (
	ReadOnly  AccessMode = "read_only"
	ReadWrite AccessMode = "read_write"
)

type ProviderCapabilities struct {
	Email      bool
	Calendar   bool
	Tasks      bool
	Contacts   bool
	Documents  bool
	AccessMode AccessMode
}

func AllProviderCapabilities(mode AccessMode) ProviderCapabilities {
	return ProviderCapabilities{
		Email:      true,
		Calendar:   true,
		Tasks:      true,
		Contacts:   true,
		Documents:  false,
		AccessMode: mode,
	}
}

func AllDMSCapabilities(mode AccessMode) ProviderCapabilities {
	return ProviderCapabilities{
		Documents:  true,
		AccessMode: mode,
	}
}

type Provider interface {
	ID() string
	Name() string
	Capabilities() ProviderCapabilities
}
