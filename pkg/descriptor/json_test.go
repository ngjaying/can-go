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
	"encoding/json"
	"testing"

	"gotest.tools/v3/assert"
)

func TestSignalJson(t *testing.T) {
	s := &Signal{
		Name:        "TestSignal",
		IsSigned:    false,
		IsBigEndian: true,
		Offset:      -1,
		Scale:       3.0517578125e-05,
		Length:      10,
		Start:       32,
		Min:         0,
		Max:         1,
		OffsetInt:   int64(-1000000000000000),
		UnitInt:     int64(1000000000000000),
	}
	str, err := json.Marshal(s)
	assert.NilError(t, err)
	assert.Equal(t, string(str), `{"name":"TestSignal","start":32,"length":10,"isBigEndian":true,"isSigned":false,"isMultiplexer":false,"isMultiplexed":false,"multiplexerValue":0,"offset":-1,"scale":0.000030517578125,"min":0,"max":1}`)
	ns := &Signal{}
	err = json.Unmarshal(str, ns)
	assert.NilError(t, err)
	assert.DeepEqual(t, ns, s)
	assert.Equal(t, ns.AllInt, false)
	assert.Equal(t, ns.OffsetInt, int64(-1000000000000000))
	assert.Equal(t, ns.UnitInt, int64(1000000000000000))
}

func TestDatabase(t *testing.T) {
	Sep = "#"
	HasBus = true
	FrameName = 1
	defer revert()
	s := &Signal{
		Name:        "TestSignal",
		LongName:    "Bus1#0x93#TestSignal",
		IsSigned:    false,
		IsBigEndian: true,
		Offset:      -1,
		Scale:       3.0517578125e-05,
		Length:      10,
		Start:       32,
		Min:         0,
		Max:         1,
		AllInt:      false,
		OffsetInt:   int64(-1000000000000000),
		UnitInt:     int64(1000000000000000),
	}
	m := &Message{
		Name:       "AsdmChas1Fr01",
		ID:         147,
		Bus:        "Bus1",
		IsExtended: false,
		Length:     8,
		Signals: []*Signal{
			s, s, s,
		},
	}
	d := &Database{
		SourceFile: "test.dbc",
		Version:    "v1",
		BusName:    "Bus1",
		Id:         1,
		Messages:   []*Message{m, m, m},
	}
	str, err := json.Marshal(d)
	assert.NilError(t, err)
	assert.Equal(t, string(str), `{"sourceFile":"test.dbc","version":"v1","name":"Bus1","id":1,"messages":[{"name":"AsdmChas1Fr01","id":147,"length":8,"signals":[{"name":"TestSignal","start":32,"length":10,"isBigEndian":true,"isSigned":false,"isMultiplexer":false,"isMultiplexed":false,"multiplexerValue":0,"offset":-1,"scale":0.000030517578125,"min":0,"max":1},{"name":"TestSignal","start":32,"length":10,"isBigEndian":true,"isSigned":false,"isMultiplexer":false,"isMultiplexed":false,"multiplexerValue":0,"offset":-1,"scale":0.000030517578125,"min":0,"max":1},{"name":"TestSignal","start":32,"length":10,"isBigEndian":true,"isSigned":false,"isMultiplexer":false,"isMultiplexed":false,"multiplexerValue":0,"offset":-1,"scale":0.000030517578125,"min":0,"max":1}]},{"name":"AsdmChas1Fr01","id":147,"length":8,"signals":[{"name":"TestSignal","start":32,"length":10,"isBigEndian":true,"isSigned":false,"isMultiplexer":false,"isMultiplexed":false,"multiplexerValue":0,"offset":-1,"scale":0.000030517578125,"min":0,"max":1},{"name":"TestSignal","start":32,"length":10,"isBigEndian":true,"isSigned":false,"isMultiplexer":false,"isMultiplexed":false,"multiplexerValue":0,"offset":-1,"scale":0.000030517578125,"min":0,"max":1},{"name":"TestSignal","start":32,"length":10,"isBigEndian":true,"isSigned":false,"isMultiplexer":false,"isMultiplexed":false,"multiplexerValue":0,"offset":-1,"scale":0.000030517578125,"min":0,"max":1}]},{"name":"AsdmChas1Fr01","id":147,"length":8,"signals":[{"name":"TestSignal","start":32,"length":10,"isBigEndian":true,"isSigned":false,"isMultiplexer":false,"isMultiplexed":false,"multiplexerValue":0,"offset":-1,"scale":0.000030517578125,"min":0,"max":1},{"name":"TestSignal","start":32,"length":10,"isBigEndian":true,"isSigned":false,"isMultiplexer":false,"isMultiplexed":false,"multiplexerValue":0,"offset":-1,"scale":0.000030517578125,"min":0,"max":1},{"name":"TestSignal","start":32,"length":10,"isBigEndian":true,"isSigned":false,"isMultiplexer":false,"isMultiplexed":false,"multiplexerValue":0,"offset":-1,"scale":0.000030517578125,"min":0,"max":1}]}]}`)
	nd := &Database{}
	err = json.Unmarshal(str, nd)
	assert.NilError(t, err)
	assert.DeepEqual(t, nd, d)
}

func TestDatabase2(t *testing.T) {
	Sep = "."
	HasBus = true
	FrameName = 2
	defer revert()
	s := &Signal{
		Name:        "TestSignal",
		LongName:    "Bus1.0x093.TestSignal",
		IsSigned:    false,
		IsBigEndian: true,
		Offset:      -1,
		Scale:       3.0517578125e-05,
		Length:      10,
		Start:       32,
		Min:         0,
		Max:         1,
		AllInt:      false,
		OffsetInt:   int64(-1000000000000000),
		UnitInt:     int64(1000000000000000),
	}
	m := &Message{
		Name:       "AsdmChas1Fr01",
		ID:         147,
		FrameId:    "0x093",
		Bus:        "Bus1",
		IsExtended: false,
		Length:     8,
		Signals: []*Signal{
			s, s, s,
		},
	}
	d := &Database{
		SourceFile: "test.dbc",
		Version:    "v1",
		BusName:    "Bus1",
		Id:         1,
		Messages:   []*Message{m, m, m},
	}
	str, err := json.Marshal(d)
	assert.NilError(t, err)
	assert.Equal(t, string(str), `{"sourceFile":"test.dbc","version":"v1","name":"Bus1","id":1,"messages":[{"name":"AsdmChas1Fr01","id":147,"frameId":"0x093","length":8,"signals":[{"name":"TestSignal","start":32,"length":10,"isBigEndian":true,"isSigned":false,"isMultiplexer":false,"isMultiplexed":false,"multiplexerValue":0,"offset":-1,"scale":0.000030517578125,"min":0,"max":1},{"name":"TestSignal","start":32,"length":10,"isBigEndian":true,"isSigned":false,"isMultiplexer":false,"isMultiplexed":false,"multiplexerValue":0,"offset":-1,"scale":0.000030517578125,"min":0,"max":1},{"name":"TestSignal","start":32,"length":10,"isBigEndian":true,"isSigned":false,"isMultiplexer":false,"isMultiplexed":false,"multiplexerValue":0,"offset":-1,"scale":0.000030517578125,"min":0,"max":1}]},{"name":"AsdmChas1Fr01","id":147,"frameId":"0x093","length":8,"signals":[{"name":"TestSignal","start":32,"length":10,"isBigEndian":true,"isSigned":false,"isMultiplexer":false,"isMultiplexed":false,"multiplexerValue":0,"offset":-1,"scale":0.000030517578125,"min":0,"max":1},{"name":"TestSignal","start":32,"length":10,"isBigEndian":true,"isSigned":false,"isMultiplexer":false,"isMultiplexed":false,"multiplexerValue":0,"offset":-1,"scale":0.000030517578125,"min":0,"max":1},{"name":"TestSignal","start":32,"length":10,"isBigEndian":true,"isSigned":false,"isMultiplexer":false,"isMultiplexed":false,"multiplexerValue":0,"offset":-1,"scale":0.000030517578125,"min":0,"max":1}]},{"name":"AsdmChas1Fr01","id":147,"frameId":"0x093","length":8,"signals":[{"name":"TestSignal","start":32,"length":10,"isBigEndian":true,"isSigned":false,"isMultiplexer":false,"isMultiplexed":false,"multiplexerValue":0,"offset":-1,"scale":0.000030517578125,"min":0,"max":1},{"name":"TestSignal","start":32,"length":10,"isBigEndian":true,"isSigned":false,"isMultiplexer":false,"isMultiplexed":false,"multiplexerValue":0,"offset":-1,"scale":0.000030517578125,"min":0,"max":1},{"name":"TestSignal","start":32,"length":10,"isBigEndian":true,"isSigned":false,"isMultiplexer":false,"isMultiplexed":false,"multiplexerValue":0,"offset":-1,"scale":0.000030517578125,"min":0,"max":1}]}]}`)
	nd := &Database{}
	err = json.Unmarshal(str, nd)
	assert.NilError(t, err)
	assert.DeepEqual(t, nd, d)
}
