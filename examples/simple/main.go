package main

import (
	"fmt"
	"log"

	"github.com/NumberMan1/stately"
)

// 这是一个最简单的示例，用于演示 Stately 的基本用法。
func main() {
	// 1. 定义状态和事件
	const (
		StateIdle    = stately.State("Idle")    // 空闲状态
		StateRunning = stately.State("Running") // 运行状态

		EventStart = stately.Event("Start") // 开始事件
		EventStop  = stately.Event("Stop")  // 停止事件
	)

	// 2. 定义转换规则
	transitions := []stately.Transition{
		{
			From:  StateIdle,
			Event: EventStart,
			To:    StateRunning,
			Action: func() error {
				fmt.Println("  -> Action: 设备已启动。")
				return nil
			},
		},
		{
			From:  StateRunning,
			Event: EventStop,
			To:    StateIdle,
			Action: func() error {
				fmt.Println("  -> Action: 设备已停止。")
				return nil
			},
		},
	}

	// 3. 创建一个新的状态机实例
	sm, err := stately.NewStateMachine(StateIdle, transitions)
	if err != nil {
		log.Fatalf("创建状态机失败: %v", err)
	}

	fmt.Printf("初始状态: %s\n", sm.GetCurrentState())

	// 4. 触发事件来改变状态
	fmt.Println("\n发送 'Start' 事件...")
	if err := sm.ProcessEvent(EventStart); err != nil {
		log.Printf("错误: %v", err)
	}
	fmt.Printf("当前状态: %s\n", sm.GetCurrentState())

	fmt.Println("\n发送 'Stop' 事件...")
	if err := sm.ProcessEvent(EventStop); err != nil {
		log.Printf("错误: %v", err)
	}
	fmt.Printf("当前状态: %s\n", sm.GetCurrentState())

	// 5. 尝试一个无效的事件
	fmt.Println("\n发送一个无效的 'Stop' 事件 (当前已是 Idle)...")
	if err := sm.ProcessEvent(EventStop); err != nil {
		fmt.Printf("捕获到预期错误: %v\n", err)
	}
	fmt.Printf("最终状态: %s\n", sm.GetCurrentState())
}
