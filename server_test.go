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

package pimmcp_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	pimmcp "github.com/tdrn-org/pim-mcp"
	"github.com/tdrn-org/pim-mcp/config"
)

func TestStartStopServer(t *testing.T) {
	cfg, err := config.Load("testdata/pim-mcp.toml")
	require.NoError(t, err)
	server, err := pimmcp.StartServer(t.Context(), cfg)
	require.NoError(t, err)
	go func() {
		err := server.Run(t.Context())
		require.NoError(t, err)
	}()

	err = server.Ping(t.Context())
	require.NoError(t, err)

	err = server.Shutdown(t.Context())
	require.NoError(t, err)
	err = server.Close()
	require.NoError(t, err)
}
