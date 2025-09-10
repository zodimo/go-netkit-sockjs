package client

import (
	"encoding/json"
	"fmt"
)

// SockJSFrameType represents the type of SockJS protocol frame
type SockJSFrameType byte

const (
	// FrameOpen ('o') - Connection establishment confirmation
	FrameOpen SockJSFrameType = 'o'
	// FrameHeartbeat ('h') - Keep-alive signal every 25 seconds
	FrameHeartbeat SockJSFrameType = 'h'
	// FrameArray ('a') - JSON array of application messages
	FrameArray SockJSFrameType = 'a'
	// FrameClose ('c') - Connection termination with status/reason
	FrameClose SockJSFrameType = 'c'
)

// String returns the string representation of the frame type
func (f SockJSFrameType) String() string {
	return string(f)
}

var _ SockJSFrame[any] = (*sockJSFrame[any])(nil)

type RawSockJSFrame interface {
	GetType() SockJSFrameType
	GetPayloadBytes() []byte
}
type SockJSFrame[T any] interface {
	GetType() SockJSFrameType
	GetPayload() T
	GetPayloadBytes() []byte
}

type rawSockJSFrame struct {
	Type         SockJSFrameType
	PayloadBytes []byte
}

func (f *rawSockJSFrame) GetType() SockJSFrameType {
	return f.Type
}
func (f *rawSockJSFrame) GetPayloadBytes() []byte {
	return f.PayloadBytes
}

type sockJSFrame[T any] struct {
	Type         SockJSFrameType
	Payload      T
	PayloadBytes []byte
}

func NewSockJSFrame[T any](frameType SockJSFrameType, payload T, payloadBytes []byte) SockJSFrame[T] {
	return &sockJSFrame[T]{
		Type:         frameType,
		Payload:      payload,
		PayloadBytes: payloadBytes,
	}
}

func (f *sockJSFrame[T]) GetType() SockJSFrameType {
	return f.Type
}
func (f *sockJSFrame[T]) GetPayload() T {
	return f.Payload
}
func (f *sockJSFrame[T]) GetPayloadBytes() []byte {
	return f.PayloadBytes
}

type CloseFrame struct {
	Code   int
	Reason string
}

func (f *CloseFrame) AsBytes() ([]byte, error) {
	closeData := []interface{}{f.Code, f.Reason}
	return json.Marshal(closeData)
}

type MessageFrame struct {
	Messages []string
}

func (f *MessageFrame) AsBytes() ([]byte, error) {
	return json.Marshal(f.Messages)
}

func NewCloseFrame(code int, reason string) (SockJSFrame[CloseFrame], error) {
	frame := CloseFrame{
		Code:   code,
		Reason: reason,
	}
	frameBytes, err := frame.AsBytes()
	if err != nil {
		return nil, fmt.Errorf("failed to serialize close frame: %v", err)
	}
	return NewSockJSFrame[CloseFrame](FrameClose, frame, frameBytes), nil
}

func NewMessageFrame(messages []string) (SockJSFrame[[]string], error) {
	frame := MessageFrame{
		Messages: messages,
	}
	frameBytes, err := frame.AsBytes()
	if err != nil {
		return nil, fmt.Errorf("failed to serialize messages: %v", err)
	}
	return NewSockJSFrame[[]string](FrameArray, messages, frameBytes), nil
}

// GenerateHeartbeat creates heartbeat frames with timer-based scheduling
func NewHeartbeatFrame() SockJSFrame[string] {
	return NewSockJSFrame[string](FrameHeartbeat, "", []byte{})
}

// each freame has type and typed payload

// // ParseIncomingData parses raw transport data into SockJS frames
// // This handles the wire format parsing with comprehensive error checking
// func (sph *SockJSProtocolHandlerImpl) ParseIncomingData(data []byte) ([]SockJSFrame, error) {
// 	if len(data) == 0 {
// 		return nil, NewInvalidFrameError("empty frame data")
// 	}

// 	var frames []SockJSFrame

// 	// SockJS frames are newline-separated on the wire
// 	lines := bytes.Split(data, []byte("\n"))

// 	for _, line := range lines {
// 		line = bytes.TrimSpace(line)
// 		if len(line) == 0 {
// 			continue // Skip empty lines
// 		}

// 		// Parse individual frame
// 		frame, err := sph.parseSingleFrame(line)
// 		if err != nil {
// 			sph.parseErrors++
// 			return nil, err
// 		}

// 		frames = append(frames, frame)
// 	}

// 	return frames, nil
// }

// parseSingleFrame parses a single SockJS frame from wire format
func ParseSingleFrame(data []byte) (RawSockJSFrame, error) {
	if len(data) < 1 {
		return nil, NewInvalidFrameError("frame too short")
	}

	// First character is the frame type
	frameType := SockJSFrameType(data[0])

	// Validate frame type
	switch frameType {
	case FrameOpen, FrameHeartbeat, FrameArray, FrameClose:
		// Valid frame types
	default:
		return nil, NewInvalidFrameError("unknown frame type: " + string(frameType))
	}

	// Payload is everything after the first character
	var payload string
	if len(data) > 1 {
		payload = string(data[1:])
	}

	return &rawSockJSFrame{
		Type:         frameType,
		PayloadBytes: []byte(payload),
	}, nil
}

// SerializeFrame converts SockJS frames to wire format
func SerializeFrame(frame SockJSFrame[any]) []byte {
	// SockJS wire format: <type><payload>\n
	result := make([]byte, 0, len(frame.GetPayloadBytes())+2)
	result = append(result, byte(frame.GetType()))
	result = append(result, frame.GetPayloadBytes()...)
	result = append(result, '\n')

	return result
}
