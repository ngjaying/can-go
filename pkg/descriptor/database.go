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
	"fmt"
	"path"
	"strings"
)

// MultiDB defines multiple buses
type MultiDB struct {
	// SourceFile of the database.
	SourceFile string `json:"sourceFile"`
	// Version of the database.
	Version string `json:"version"`
	// Buses
	Buses []*Database `json:"buses"`
}

// Database represents a CAN database.
type Database struct {
	// SourceFile of the database.
	//
	// Example:
	//  github.com/einride/can-databases/dbc/j1939.dbc
	SourceFile string `json:"sourceFile"`
	// Version of the database.
	Version string `json:"version"`
	// Name bus name
	BusName string `json:"name,omitempty"`
	// Id bus id
	Id uint8 `json:"id,omitempty"`
	// Messages in the database.
	Messages []*Message `json:"messages"`
	// Nodes in the database.
	Nodes []*Node `json:"-"`
}

func (d *Database) UnmarshalJSON(data []byte) error {
	type Alias Database
	m1 := &Alias{}
	err := json.Unmarshal(data, m1)
	if err != nil {
		return err
	}
	for _, message := range m1.Messages {
		message.Bus = m1.BusName
		for _, signal := range message.Signals {
			if signal.IsMultiplexer {
				if message.IsMultiplex {
					return fmt.Errorf("multiple multiplexer signals: %s & %s", message.MultiplexerSig.Name, signal.Name)
				} else {
					message.IsMultiplex = true
					message.MultiplexerSig = signal
				}
			}
			if signal.LongName == "" {
				if HasBus {
					signal.LongName = message.Bus + Sep
				}
				var frameId string
				switch FrameName {
				case 0:
					frameId = message.Name
				case 1:
					frameId = fmt.Sprintf("0x%X", message.ID)
				case 2:
					frameId = message.FrameId
				}
				signal.LongName = signal.LongName + frameId + Sep + signal.Name
			}
		}
	}
	*d = Database(*m1)
	return nil
}

func (d *Database) Node(nodeName string) (*Node, bool) {
	for _, n := range d.Nodes {
		if n.Name == nodeName {
			return n, true
		}
	}
	return nil, false
}

func (d *Database) Message(id uint32) (*Message, bool) {
	for _, m := range d.Messages {
		if m.ID == id {
			return m, true
		}
	}
	return nil, false
}

func (d *Database) Signal(messageID uint32, signalName string) (*Signal, bool) {
	message, ok := d.Message(messageID)
	if !ok {
		return nil, false
	}
	for _, s := range message.Signals {
		if s.Name == signalName {
			return s, true
		}
	}
	return nil, false
}

// Description returns the name of the Database.
func (d *Database) Name() string {
	return strings.TrimSuffix(path.Base(d.SourceFile), path.Ext(d.SourceFile))
}
