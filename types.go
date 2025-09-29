package stately

// State 代表状态机中的一个状态。
type State string

// Event 代表一个可以触发状态转换的事件。
type Event string

// Action 是在状态转换期间执行的函数。
// 如果 Action 返回错误，则状态转换将被取消。
type Action func() error

// Transition 定义了一条完整的状态转换规则。
type Transition struct {
	// From 是原始状态。
	From State
	// Event 是触发此转换的事件。
	Event Event
	// To 是目标状态。
	To State
	// Action 是在转换成功执行时调用的函数（可选）。
	Action Action
}
