package decode

import (
	"log"
)

// Decoder 将一条原始消息解码为引擎使用的字符串字段。
// 同一个注册实例可能被多个消费 worker 并发调用，实现必须保证并发安全。
//
// DecodeReportFromByte 将结果写入调用方提供的非 nil map，返回事件时间戳
// （Unix 秒或毫秒）和解码错误。映射阶段会将早于 2000-01-01 UTC 的
// 时间戳（包括零）替换为当前时间；晚于当前时间的秒级时间戳也会被替换。
// m 和 b 的生命周期由调用方管理，实现不应在返回后持有或继续修改它们；
// 解析失败应返回错误，调用方不会继续处理该消息。
type Decoder interface {
	DecodeReportFromByte(m map[string]string, b []byte) (timestamp int64, err error)
}

var decoders = make(map[string]Decoder, 1)

// DefaultDecoder 是未找到指定名称时使用的解码器；默认值为 nil。
var DefaultDecoder Decoder

// RegisterDecoder 按名称注册全局解码器。应在启动消费 worker 前完成注册；
// 注册表不支持并发修改，重复名称会调用 log.Fatalln 并退出进程。
func RegisterDecoder(name string, d Decoder) {
	if _, ok := decoders[name]; ok {
		log.Fatalln(name + " decoder duplic register")
	}
	decoders[name] = d
}

// GetDecoder 按名称查找解码器；未注册时返回 DefaultDecoder，可能为 nil。
func GetDecoder(name string) Decoder {
	if d, ok := decoders[name]; ok {
		return d
	}
	return DefaultDecoder
}

// SetDefaultDecoder 设置未命中名称时的回退解码器；应在并发处理开始前调用。
func SetDefaultDecoder(d Decoder) {
	DefaultDecoder = d
}
