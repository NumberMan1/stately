package stately

import (
	"fmt"
	"sync"
)

// StateMachine 是状态机的核心结构。
// 它管理当前状态、转换规则，并确保并发安全。
type StateMachine struct {
	mu           sync.Mutex
	currentState State
	transitions  map[State]map[Event]Transition
	// wal 是预写日志的实例，如果未启用则为 nil。
	wal walWriter
}

// NewStateMachine 创建一个新的状态机实例。
// 它需要一个初始状态、一个转换规则列表以及任意数量的可选配置项。
func NewStateMachine(initialState State, transitions []Transition, opts ...Option) (*StateMachine, error) {
	sm := &StateMachine{
		currentState: initialState,
		transitions:  make(map[State]map[Event]Transition),
	}

	// 将转换规则列表转换为更高效的 map 结构，便于查找。
	for _, t := range transitions {
		if _, ok := sm.transitions[t.From]; !ok {
			sm.transitions[t.From] = make(map[Event]Transition)
		}
		sm.transitions[t.From][t.Event] = t
	}

	// 应用所有传入的配置选项。
	for _, opt := range opts {
		if err := opt(sm); err != nil {
			return nil, fmt.Errorf("failed to apply option: %w", err)
		}
	}

	return sm, nil
}

// GetCurrentState 返回状态机的当前状态。
func (sm *StateMachine) GetCurrentState() State {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	return sm.currentState
}

// ProcessEvent 处理一个给定的事件，并尝试根据规则进行状态转换。
// 这是一个原子操作。
func (sm *StateMachine) ProcessEvent(event Event) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	// 查找当前状态下是否有对应事件的转换规则。
	events, ok := sm.transitions[sm.currentState]
	if !ok {
		return fmt.Errorf("state '%s' has no defined transitions", sm.currentState)
	}

	transition, ok := events[event]
	if !ok {
		return fmt.Errorf("in state '%s', event '%s' is not a valid event", sm.currentState, event)
	}

	// 如果启用了 WAL，先将转换意图写入日志。
	if sm.wal != nil {
		err := sm.wal.WriteEntry(sm.currentState, transition.To, event)
		if err != nil {
			// 日志写入失败是严重错误，必须中止状态转换。
			return fmt.Errorf("CRITICAL: failed to write to WAL before state transition: %w", err)
		}
	}

	// 执行与转换关联的 Action。
	if transition.Action != nil {
		if err := transition.Action(); err != nil {
			// 如果业务逻辑执行失败，状态不应该转换。
			return fmt.Errorf("action for event '%s' in state '%s' failed: %w", event, sm.currentState, err)
		}
	}

	// 更新状态机的当前状态。
	sm.currentState = transition.To
	return nil
}

// Close 安全地关闭状态机及其所有资源（例如 WAL 文件）。
func (sm *StateMachine) Close() error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if sm.wal != nil {
		return sm.wal.Close()
	}
	return nil
}
