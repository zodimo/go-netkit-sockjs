package client

import "github.com/zodimo/go-mealy/mealy"

// SockJS Connection States
type SMState string

const (
	SMConnecting mealy.MachineState = "connecting"
	SMOpen       mealy.MachineState = "open"
	SMClosing    mealy.MachineState = "closing"
	SMClosed     mealy.MachineState = "closed"
)

// SockJS Frame Types (Inputs = Actions)
const (
	ActionOpen      mealy.Action = "o" // 'o' - Open Frame
	ActionHeartbeat mealy.Action = "h" // 'h' - Heartbeat Frame
	ActionMessage   mealy.Action = "a" // 'a' - Message Frame
	ActionClose     mealy.Action = "c" // 'c' - Close Frame
)

// Server Actions (Outputs)
const (
	OutputSendOpen      mealy.Output = "SEND_OPEN"
	OutputSendHeartbeat mealy.Output = "SEND_HEARTBEAT"
	OutputSendMessage   mealy.Output = "SEND_MESSAGE"
	OutputSendClose     mealy.Output = "SEND_CLOSE"
	OutputNone          mealy.Output = "NONE"
)

func NewSockJSMachine() (mealy.Machine, error) {
	builder := mealy.NewMachineBuilder("sockjs-protocol")
	builder.SetInitialState(SMConnecting)
	builder.AddTransition(mealy.Transition{
		Action:    ActionOpen,
		FromState: SMConnecting,
		ToState:   SMOpen,
		Output:    OutputSendOpen,
	})
	builder.AddTransition(mealy.Transition{
		Action:    ActionHeartbeat,
		FromState: SMOpen,
		ToState:   SMOpen,
		Output:    OutputSendHeartbeat,
	})
	builder.AddTransition(mealy.Transition{
		Action:    ActionMessage,
		FromState: SMOpen,
		ToState:   SMOpen,
		Output:    OutputSendMessage,
	})
	builder.AddTransition(mealy.Transition{
		Action:    ActionClose,
		FromState: SMOpen,
		ToState:   SMClosing,
		Output:    OutputSendClose,
	})
	builder.AddTransition(mealy.Transition{
		Action:    ActionClose,
		FromState: SMClosing,
		ToState:   SMClosed,
		Output:    OutputNone,
	})

	return builder.Build()
}
