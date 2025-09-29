package stately

import (
	"errors"
	"sync"
	"testing"
)

// 辅助函数，用于定义一个简单的状态机以供测试
func getTestMachine() *StateMachine {
	transitions := []Transition{
		{From: "A", Event: "E1", To: "B"},
		{From: "B", Event: "E2", To: "C", Action: func() error { return nil }},
		{From: "B", Event: "E3", To: "D", Action: func() error { return errors.New("action failed") }},
	}
	sm, _ := NewStateMachine("A", transitions)
	return sm
}

func TestGetCurrentState(t *testing.T) {
	sm := getTestMachine()
	if sm.GetCurrentState() != "A" {
		t.Errorf("expected initial state to be 'A', got '%s'", sm.GetCurrentState())
	}
}

func TestProcessEvent_SuccessfulTransition(t *testing.T) {
	sm := getTestMachine()
	err := sm.ProcessEvent("E1")
	if err != nil {
		t.Errorf("expected no error for valid transition, got %v", err)
	}
	if sm.GetCurrentState() != "B" {
		t.Errorf("expected state to be 'B' after event E1, got '%s'", sm.GetCurrentState())
	}
}

func TestProcessEvent_InvalidEvent(t *testing.T) {
	sm := getTestMachine()
	err := sm.ProcessEvent("INVALID_EVENT")
	if err == nil {
		t.Errorf("expected an error for an invalid event, but got nil")
	}
	if sm.GetCurrentState() != "A" {
		t.Errorf("state should not change on invalid event, but it did")
	}
}

func TestProcessEvent_ActionFailure(t *testing.T) {
	sm := getTestMachine()
	sm.ProcessEvent("E1") // A -> B

	err := sm.ProcessEvent("E3") // B -> D, with failing action
	if err == nil {
		t.Errorf("expected an error when action fails, but got nil")
	}
	if sm.GetCurrentState() != "B" {
		t.Errorf("state should not change when action fails, got '%s'", sm.GetCurrentState())
	}
}

func TestProcessEvent_Concurrency(t *testing.T) {
	sm := getTestMachine()
	var wg sync.WaitGroup
	// 从状态A到状态B只能成功一次
	successCount := 0
	mu := sync.Mutex{}

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := sm.ProcessEvent("E1")
			if err == nil {
				mu.Lock()
				successCount++
				mu.Unlock()
			}
		}()
	}

	wg.Wait()

	if successCount != 1 {
		t.Errorf("expected exactly one successful transition, got %d", successCount)
	}
	if sm.GetCurrentState() != "B" {
		t.Errorf("final state should be 'B', got '%s'", sm.GetCurrentState())
	}
}
