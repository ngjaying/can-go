package descriptor

import (
	"encoding/json"
	"fmt"
	"time"

	"go.einride.tech/can"
)

// Message describes a CAN message.
type Message struct {
	// Description of the message.
	Name string `json:"name"`
	// Bus name of the message
	Bus string `json:"bus,omitempty"`
	// ID of the message.
	ID uint32 `json:"id"`
	// Frame id hex string
	FrameId string `json:"frameId,omitempty"`
	// IsExtended is true if the message is an extended CAN message.
	IsExtended bool `json:"-"`
	// SendType is the message's send type.
	SendType SendType `json:"-"`
	// Length in bytes.
	Length uint16 `json:"length"`
	// Description of the message.
	Description string `json:"description,omitempty"`
	// Signals in the message payload.
	Signals []*Signal `json:"signals"`
	// SenderNode is the name of the node sending the message.
	SenderNode string `json:"-"`
	// CycleTime is the cycle time of a cyclic message.
	CycleTime time.Duration `json:"-"`
	// DelayTime is the allowed delay between cyclic message sends.
	DelayTime time.Duration `json:"-"`
}

func (m *Message) UnmarshalJSON(data []byte) error {
	type Alias Message
	m1 := &Alias{}
	err := json.Unmarshal(data, m1)
	if err != nil {
		return err
	}
	for _, signal := range m1.Signals {
		if signal.LongName == "" {
			if HasBus {
				signal.LongName = m1.Bus + Sep
			}
			var frameId string
			switch FrameName {
			case 0:
				frameId = m1.Name
			case 1:
				frameId = fmt.Sprintf("0x%X", m1.ID)
			case 2:
				frameId = m1.FrameId
			}
			signal.LongName = signal.LongName + frameId + Sep + signal.Name
		}
	}
	*m = Message(*m1)
	return nil
}

// MultiplexerSignal returns the message's multiplexer signal.
func (m *Message) MultiplexerSignal() (*Signal, bool) {
	for _, s := range m.Signals {
		if s.IsMultiplexer {
			return s, true
		}
	}
	return nil, false
}

// Decode decodes a can Payload into a decoded signal array.
func (m *Message) Decode(p *can.Payload) []DecodedSignal {
	var data can.Data
	if m.Length <= 8 {
		copy(data[:], p.Data)
	}

	// Check for multiplexing
	var multiplexerValue uint
	multiplexerSignal, isMultiplexed := m.MultiplexerSignal()
	if isMultiplexed {
		if m.Length > 8 {
			multiplexerValue = uint(multiplexerSignal.DecodePayload(p))
		} else {
			multiplexerValue = uint(multiplexerSignal.Decode(data))
		}
	}

	var signals []DecodedSignal
	for _, signal := range m.Signals {
		var valueDesc string
		var value float64

		if signal.IsMultiplexed {
			if signal.MultiplexerValue != multiplexerValue {
				continue
			}
		}

		if m.Length > 8 {
			valueDesc, _ = signal.UnmarshalValueDescriptionPayload(p)
			value = signal.DecodePayload(p)
		} else {
			valueDesc, _ = signal.UnmarshalValueDescription(data)
			value = signal.Decode(data)
		}

		s := DecodedSignal{
			Value:       value,
			Description: valueDesc,
			Signal:      signal,
		}

		signals = append(signals, s)
	}
	return signals
}

// DecodeToMap decodes a can Payload into a decoded signal array.
// Do not handle canFD yet
func (m *Message) DecodeToMap(p *can.Frame, result map[string]interface{}) {
	signals := m.Decode(&can.Payload{Data: p.Data[:]})
	for _, s := range signals {
		result[s.Signal.Name] = s.Value
	}
}
