package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/NumberMan1/stately"
)

// 这是一个更复杂的示例，模拟订单处理流程，并演示 WAL 功能。
func main() {
	// 1. 定义订单相关的状态和事件
	const (
		StatePendingPayment = stately.State("PendingPayment")
		StatePaid           = stately.State("Paid")
		StateShipped        = stately.State("Shipped")
		StateCompleted      = stately.State("Completed")
		StateCancelled      = stately.State("Cancelled")

		EventPay     = stately.Event("Pay")
		EventShip    = stately.Event("Ship")
		EventConfirm = stately.Event("Confirm")
		EventCancel  = stately.Event("Cancel")
	)

	// 2. 定义订单状态机的转换规则
	orderTransitions := []stately.Transition{
		{
			From: StatePendingPayment, Event: EventPay, To: StatePaid,
			Action: func() error {
				fmt.Println("  -> Action: 支付成功，更新订单状态。")
				time.Sleep(50 * time.Millisecond) // 模拟数据库操作
				return nil
			},
		},
		{
			From: StatePendingPayment, Event: EventCancel, To: StateCancelled,
			Action: func() error { fmt.Println("  -> Action: 订单在支付前被取消。"); return nil },
		},
		{
			From: StatePaid, Event: EventShip, To: StateShipped,
			Action: func() error { fmt.Println("  -> Action: 通知仓库发货。"); return nil },
		},
		{
			From: StatePaid, Event: EventCancel, To: StateCancelled,
			Action: func() error {
				fmt.Println("  -> Action: 订单已支付但被取消，需要处理退款。")
				return nil
			},
		},
		{
			From: StateShipped, Event: EventConfirm, To: StateCompleted,
			Action: func() error { fmt.Println("  -> Action: 用户确认收货，订单完成。"); return nil },
		},
	}

	// 演示高可靠性模式
	fmt.Println("=============================================")
	fmt.Println("### 演示: 高可靠性订单状态机 (启用 WAL) ###")
	fmt.Println("=============================================")

	const walFile = "order_flow.wal"
	// 每次演示前清理旧的日志文件
	_ = os.Remove(walFile)

	// 3. 使用 WithWAL 选项来创建状态机
	sm, err := stately.NewStateMachine(StatePendingPayment, orderTransitions, stately.WithWAL(walFile))
	if err != nil {
		log.Fatalf("创建带 WAL 的状态机失败: %v", err)
	}
	// 确保在程序结束时关闭文件句柄
	defer sm.Close()

	fmt.Printf("初始状态: %s\n\n", sm.GetCurrentState())

	// 4. 模拟订单流程
	sm.ProcessEvent(EventPay)
	fmt.Printf("当前状态: %s\n\n", sm.GetCurrentState())

	sm.ProcessEvent(EventShip)
	fmt.Printf("当前状态: %s\n\n", sm.GetCurrentState())

	sm.ProcessEvent(EventConfirm)
	fmt.Printf("当前状态: %s\n\n", sm.GetCurrentState())

	// 5. 打印 WAL 日志内容进行验证
	fmt.Println("--- 查看 WAL 日志文件内容 ---")
	content, err := os.ReadFile(walFile)
	if err != nil {
		log.Fatalf("读取 WAL 文件失败: %v", err)
	}
	fmt.Print(string(content))
	fmt.Println("--- 日志文件内容结束 ---")
}
