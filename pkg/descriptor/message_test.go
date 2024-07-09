// Copyright 2024 EMQ Technologies Co., Ltd.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package descriptor

import (
	"testing"

	"gotest.tools/v3/assert"
	is "gotest.tools/v3/assert/cmp"
)

func TestMessage_MultiplexerSignal(t *testing.T) {
	mux := &Signal{
		Name:          "Mux",
		IsMultiplexer: true,
	}
	m := &Message{
		Signals: []*Signal{
			{Name: "NotMux"},
			mux,
			{Name: "AlsoNotMux"},
		},
	}
	actualMux, ok := m.MultiplexerSignal()
	assert.Assert(t, ok)
	assert.DeepEqual(t, mux, actualMux)
}

func TestMessage_MultiplexerSignal_NotFound(t *testing.T) {
	m := &Message{
		Signals: []*Signal{
			{Name: "NotMux"},
			{Name: "AlsoNotMux"},
		},
	}
	actualMux, ok := m.MultiplexerSignal()
	assert.Assert(t, !ok)
	assert.Assert(t, is.Nil(actualMux))
}
