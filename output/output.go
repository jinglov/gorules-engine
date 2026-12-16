// Package output defines output destinations for asynchronously processed results.
package output

import (
	"fmt"
	"sync"
)

// Output 是异步规则命中结果的投递接口。调用方通过 Register 注册实例，
// 规则的 SendTo 选择注册名称；SyncCalculate 直接返回结果，不调用 Output。
//
// Send 可能被多个输出 worker 并发调用，实现必须保证并发安全，并负责重试
// 和实例生命周期。data 及其 Ext 必须视为只读；若需修改应先复制。Send
// 返回最终错误时，引擎记录日志及指标但不重试。调用方应先停止引擎并等待
// worker 退出，再关闭实现持有的连接或文件。
type Output interface {
	Send(data *OutputData) error
}

// OutputData 是规则命中、输出表达式计算和去重后的单条结果；一次命中
// 可以展开为多条结果。所有时间戳均为 Unix 毫秒。
type OutputData struct {
	DataSource     string            `json:"data_source"`     // 创建引擎时使用的名称，并非每条输入的唯一标识。
	Cid            string            `json:"cid"`             // 数据业务方标识，由规则 CID 表达式计算，用于区分业务方。
	ReasonCode     string            `json:"reason_code"`     // 命中的静态或动态原因码。
	TagCode        int               `json:"tag_code"`        // PushMapping 命中的标签码；未命中时为 0。
	IsGlobal       bool              `json:"is_global"`       // 标签是否匹配全局标签配置。
	Key            string            `json:"key"`             // 输出表达式生成的非空 key。
	KeyType        string            `json:"key_type"`        // 输出规则定义的 key 类型。
	Timestamp      int64             `json:"timestamp"`       // 结果生成时间。
	DataTimestamp  int64             `json:"data_timestamp"`  // 映射后的事件时间。
	StartTimestamp int64             `json:"start_timestamp"` // 事件开始处理的时间。
	EndTimestamp   int64             `json:"end_timestamp"`   // 结果生成时的结束时间。
	Ext            map[string]string `json:"ext"`             // Rule.Data 列出的事件字段；多个结果可能共享此 map。
}

var registry = struct {
	sync.RWMutex
	outputs map[string]Output
}{outputs: make(map[string]Output)}

// Register 按逻辑名称注册进程级 Output；规则的 SendTo 应与名称一致。
// 空名称、nil 接口或重复名称返回错误。注册和查找支持并发；当前没有注销
// 方法，调用方应管理 Output 生命周期，并避免注册包含 nil 指针的接口值。
func Register(name string, out Output) error {
	if name == "" || out == nil {
		return fmt.Errorf("output name and implementation are required")
	}
	registry.Lock()
	defer registry.Unlock()
	if _, exists := registry.outputs[name]; exists {
		return fmt.Errorf("output %q already registered", name)
	}
	registry.outputs[name] = out
	return nil
}

// Get 根据逻辑名称查找 Output；未找到时第二个返回值为 false。
func Get(name string) (Output, bool) {
	registry.RLock()
	defer registry.RUnlock()
	out, ok := registry.outputs[name]
	return out, ok
}
