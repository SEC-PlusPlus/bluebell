// Package snowflake 基于雪花算法（Snowflake）的分布式唯一 ID 生成器。
//
// 雪花算法由 Twitter 开源，生成的 64 位整数由以下部分组成：
//
//	┌──────────────────────────────────────────────────────────────┐
//	│ 1 bit │    41 bits    │  10 bits   │       12 bits          │
//	│ 符号位 │    时间戳(ms)  │  机器节点   │     序列号(同毫秒内)     │
//	└──────────────────────────────────────────────────────────────┘
//
// 本包封装了 github.com/bwmarrin/snowflake 库，提供：
//   - Init: 初始化起始时间和机器节点 ID
//   - GenID: 生成一个全局唯一的 int64 ID
//
// 使用方法：
//
//	import "bluebell/pkg/snowflake"
//
//	func main() {
//	    // 1. 初始化：设置起始时间和机器 ID（每个节点必须唯一，范围 1~1023）
//	    if err := snowflake.Init("2024-01-01", 1); err != nil {
//	        panic(err)
//	    }
//	    // 2. 生成 ID
//	    id := snowflake.GenID()
//	    fmt.Println(id)
//	}
//
// 注意事项：
//   - startTime 格式固定为 "2006-01-02"（Go 时间格式的参考日期），表示雪花算法的 epoch（起点时间）
//   - machineID 取值范围取决于 snowflake 库的配置，默认 0~1023（10 bits）
//   - 同一毫秒内单节点可生成 4096 个不重复 ID（12 bits 序列号）
//   - 生成的 ID 趋势递增，但不保证全局连续
package snowflake

import (
	"time"

	"github.com/bwmarrin/snowflake"
)

// node 是雪花算法的节点实例，持有机器 ID 和序列号状态。
// 通过 Init 函数初始化，被 GenID 并发安全地使用。
var node *snowflake.Node

// Init 初始化雪花算法节点。
//
// 参数:
//   - startTime: epoch 起始时间，格式 "2006-01-02"，即 "年-月-日"。
//     "2006-01-02" 是 Go 语言 time 包的特殊格式常量——它代表 Go 诞生的参考时间
//     (Mon Jan 2 15:04:05 MST 2006)，你只需按此格式传入你的实际日期即可。
//   - machineID: 机器/节点编号，在同一分布式集群中每个实例必须唯一。
//     取值范围由底层库决定（默认 0~1023）。
//
// 返回值:
//   - err: 初始化失败时返回错误（如时间解析失败或 machineID 越界）
//
// 内部流程:
//  1. 使用 time.Parse 将 startTime 字符串解析为 time.Time 对象
//  2. 调用 st.UnixNano() 获取纳秒级时间戳，除以 1e6 转为毫秒并设置为 epoch
//  3. 使用 machineID 创建 snowflake.Node 实例
func Init(startTime string, machineID int64) (err error) {
	var st time.Time

	// time.Parse 将字符串按指定格式解析为 time.Time 对象。
	// 第一个参数 "2006-01-02" 是 Go 的日期格式参考（固定写法），
	// 第二个参数 startTime 是要解析的实际日期字符串（如 "2024-01-01"）。
	st, err = time.Parse("2006-01-02", startTime)
	if err != nil {
		return
	}

	// st.UnixNano() 返回自 Unix 纪元（1970-01-01 00:00:00 UTC）以来的纳秒数。
	// 除以 1e6（即 1,000,000）转换为毫秒，赋值给 snowflake.Epoch 作为算法的起始时间。
	// 雪花算法用"当前毫秒 - epoch 毫秒"作为时间戳部分，epoch 越近，有效使用年限越长。
	snowflake.Epoch = st.UnixNano() / 1000000

	// snowflake.NewNode 创建并返回一个雪花算法节点实例。
	// machineID 会被嵌入到生成的每个 ID 中（占用 10 bits），
	// 用于区分分布式环境中不同的服务实例。
	node, err = snowflake.NewNode(machineID)
	return
}

// GenID 生成一个全局唯一的 int64 ID。
//
// 并发安全：底层 node.Generate() 使用互斥锁保护序列号递增，可安全用于多个 goroutine。
//
// 返回值:
//   - int64: 新生成的雪花 ID，趋势递增
//
// 注意：调用前必须先成功调用 Init 完成初始化，否则 node 为 nil 会 panic。
func GenID() int64 {
	// node.Generate() 生成 snowflake.ID 对象。
	// 调用 .Int64() 将其转为 int64 原始数值。
	return node.Generate().Int64()
}
