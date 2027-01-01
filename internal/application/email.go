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

package application

import (
	"github.com/tdrn-org/pim-mcp/internal/domain"
)

func EmailFilterFunc(t *domain.Email, query string) bool {
	return MatchString(t.Subject, query) ||
		MatchString(t.Body, query)
}

func EmailSortFunc(e1, e2 *domain.Email) int {
	return e1.ReceivedAt.Compare(e2.ReceivedAt)
}
