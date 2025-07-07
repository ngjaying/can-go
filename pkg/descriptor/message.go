package descriptor

import (
	"time"

	"go.einride.tech/can"
)

// Message describes a CAN message.
type Message struct {
	// Description of the message.
	Name string `json:"name"`
	// Bus name of the message
	Bus string `json:"-"`
	// ID of the message.
	ID uint32 `json:"id"`
	// Frame id hex string
	FrameId string `json:"frameId,omitempty"`
	// IsExtended is true if the message is an extended CAN message.
	IsExtended bool `json:"-"`
	// SendType is the message's send type.
	SendType SendType `json:"-"`
	// IsMultiplex is true if the message have multiplexer
	IsMultiplex bool `json:"-"`
	// MultiplexerSig is the multiplexer signal
	MultiplexerSig *Signal `json:"-"`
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

// MultiplexerSignal returns the message's multiplexer signal.
func (m *Message) MultiplexerSignal() (*Signal, bool) {
	return m.MultiplexerSig, m.IsMultiplex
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

	signals := make([]DecodedSignal, 0, len(m.Signals))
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
