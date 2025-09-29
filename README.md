# Stately

一个简单、可靠且可扩展的 Go 语言状态机库。

`Stately` 旨在为您的应用程序提供一个健壮的状态管理核心，它通过简洁的 API 设计，帮助您清晰地定义和管理复杂的状态流。通过可选的预写日志（Write-Ahead Logging）功能，它还能为需要高可靠性的场景提供数据保障。

## ✨ 特性

- **类型安全**：使用 Go 的类型系统来定义状态和事件。
- **线程安全**：内置互斥锁，可在并发环境中安全使用。
- **高可靠性模式**：可选的 **预写日志 (WAL)** 功能，可在状态改变前记录意图，用于系统崩溃后的恢复和回溯。
- **灵活的动作 (Actions)**：在每次状态转换时可关联自定义的业务逻辑。
- **清晰的 API**：通过函数式选项模式进行配置，API 简洁且易于扩展。
- **高性能**：内部使用 `map` 存储转换规则，查找效率为 O(1)。

## ⚙️ 安装

```
go get [github.com/NumberMan1/stately](https://github.com/NumberMan1/stately)
```

## 🚀 快速上手

下面是一个管理用户登录状态的简单示例：

```
package main

import (
	"fmt"
	"[github.com/NumberMan1/stately](https://github.com/NumberMan1/stately)"
)

func main() {
	// 1. 定义状态和事件
	const (
		StateLoggedOut = stately.State("LoggedOut")
		StateLoggedIn  = stately.State("LoggedIn")

		EventLogin  = stately.Event("Login")
		EventLogout = stately.Event("Logout")
	)

	// 2. 定义状态转换规则
	transitions := []stately.Transition{
		{
			From:  StateLoggedOut,
			Event: EventLogin,
			To:    StateLoggedIn,
			Action: func() error {
				fmt.Println("Action: 用户登录成功，正在初始化会话...")
				return nil
			},
		},
		{
			From:  StateLoggedIn,
			Event: EventLogout,
			To:    StateLoggedOut,
			Action: func() error {
				fmt.Println("Action: 用户已登出，正在清理会话...")
				return nil
			},
		},
	}

	// 3. 创建状态机
	sm, err := stately.NewStateMachine(StateLoggedOut, transitions)
	if err != nil {
		panic(err)
	}

	fmt.Printf("初始状态: %s\n", sm.GetCurrentState())

	// 4. 处理事件
	sm.ProcessEvent(EventLogin)
	fmt.Printf("当前状态: %s\n", sm.GetCurrentState())

	sm.ProcessEvent(EventLogout)
	fmt.Printf("当前状态: %s\n", sm.GetCurrentState())
}
```

## 🛡️ 高可靠性模式 (WAL)

如果您的应用场景对状态的持久化有严格要求（例如订单处理、审批流），您可以通过 `WithWAL` 选项启用预写日志功能。

```
import "[github.com/NumberMan1/stately](https://github.com/NumberMan1/stately)"

// 在创建状态机时添加 WithWAL 选项
sm, err := stately.NewStateMachine(
    StatePending,
    orderTransitions,
    stately.WithWAL("order_events.log"), // 所有状态转换都会被记录到这个文件
)
if err != nil {
    // 处理错误
}
defer sm.Close() // 确保文件句柄被关闭

// ... 正常处理事件
sm.ProcessEvent(EventPay)
```

在启用此模式后，任何状态转换都会先被记录到日志文件中，然后再在内存中生效。这确保了即使程序意外崩溃，您也可以通过分析日志来恢复到正确的状态。

## 📄 许可证

本项目基于 [MIT License](https://www.google.com/search?q=LICENSE) 开源。