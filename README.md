实时风控系统
========

本系统实时风控系统独立出来使用
主要工作流程：消费数据 -> 解码到map[string]string -> 存储数据 -> 规则过滤 -> 输出过滤 -> 数据输出

##消费数据

数据源实现以下接口，目前系统实现了kafka
```
type DataSource interface {
	DecodeChan() chan []byte
	DecodeProcess()
	Start() error
	Close()
	Destory()
}
```

###解码到map[string]string 目前实现了json上报
```
type Decoder interface {
	DecodeReportFromByte(m map[string]string, b []byte) (timestamp int64, err error)
}
```

## 输出目标

异步输出通过 `output.Output` 接口投递。调用方注册逻辑名称，并在规则的 `SendTo` 中填写该名称：

```go
type MyOutput struct{}

func (MyOutput) Send(data *output.OutputData) error {
    // 将结果发送到外部系统；重试策略由实现方负责。
    return nil
}

err := output.Register("my-output", MyOutput{})
// Rule.SendTo = "my-output"
```

Output 必须支持并发调用；调用方负责实例生命周期。引擎不会重试发送失败，但会记录日志和 `go_rules_output_delivery_total` 指标。同步计算直接返回结果，不调用 Output。结果加工配置 `OutputRule` 和 `PushConfig` 位于 `processor` 包。

### Kafka 输出

```go
kafkaOut, err := output.NewKafkaOutput([]string{"localhost:9092"}, "risk-results", nil)
if err != nil {
    // 处理连接或配置错误
}
// 规则的 SendTo 应配置为 "risk-kafka"。
err = output.Register("risk-kafka", kafkaOut)
// 先停止引擎并等待输出 worker 结束，再调用 kafkaOut.Close()。
```

Kafka Output 使用 Sarama 同步生产者，按 Sarama 配置重试，`Send` 等待确认或最终失败。默认要求所有同步副本确认；可传入 `*sarama.Config` 配置 Kafka 版本、认证、重试等。调用方负责关闭生产者，关闭不能与发送并发。

## [规则过滤](doc/funcs.md)