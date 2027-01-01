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
	"strings"

	"github.com/tdrn-org/pim-mcp/internal/domain"
)

func TaskFilterFunc(t *domain.Task, query string) bool {
	return MatchString(t.Title, query) ||
		MatchString(t.Description, query)
}

func TaskSortFunc(t1, t2 *domain.Task) int {
	return strings.Compare(strings.ToUpper(t1.Description), strings.ToUpper(t2.Description))
}
