# gorules-engine

Go 实时规则引擎，可用于对事件进行字段映射、数据存储、规则匹配和结果输出。项目以库的形式提供，不包含独立服务或规则配置文件加载器。

## 工作流程

```text
数据源（内置 Kafka）或直接传入 map[string]string
  → 解码与字段映射
  → Saver：条件判断、执行存储表达式、写回计算结果
  → Ruler：匹配规则并生成命中结果
  → Processor：计算输出 key、去重、生成 OutputData
  → 同步返回结果，或异步投递到注册的 Output
```

## 核心概念

| 概念 | 含义和作用 |
| --- | --- |
| 事件（Input） | 一次待处理的数据，包含 `map[string]string`、事件时间戳及处理开始时间。引擎将它依次交给 Saver 和规则处理。 |
| 数据源名称（`DataSource`） | 创建 `RulesEngine` 时传入的名称，用于区分引擎/数据处理链路、输出和监控。它不是每条事件的 ID；同一个引擎处理的事件通常具有相同名称。 |
| 字段映射（`DataMapping`） | 将输入字段转换为引擎规则使用的字段名，用来适配不同来源的数据格式。 |
| Saver | 在规则匹配前按 `Filter` 决定是否执行 `Exec`，可更新存储，并通过 `ResDataKey` 把执行结果写回事件，供后续规则使用。 |
| 规则（Rule） | 用 `Filter` 判断事件是否命中，并定义 CID、原因码、输出字段、输出目标和去重配置。 |
| CID（`Cid`） | 数据业务方标识，通常用于区分多租户或不同业务方。规则的 `Cid` 是表达式，计算结果写入输出的 `Cid`，并参与输出去重、标签映射和监控，使这些处理按业务方区分。CID 不是用户 ID；存储访问控制等安全隔离仍需由接入方和基础设施保证。 |
| 日期（`TheDate` / `thedate`） | 引擎根据事件时间在运行环境本地时区生成的 `YYMMDD` 日期字符串，供当天及多天存储函数构造键、计算日期范围，也传给去重存储。它不直接出现在 `OutputData` 中。 |
| 原因码（`ReasonCode` / `ReasonExp`） | 用于描述命中的原因。`ReasonCode` 是静态值；`ReasonExp` 是动态表达式，可产生多个原因码；两者同时配置时会分别生成命中结果。 |
| 输出 key / 类型（`Key` / `KeyType`） | 指明结果关联的对象及其类型，例如用户 ID / `user`、设备 ID / `device`。`OutputRule.Exec` 计算 key，`OutputRule.KeyType` 配置类型；一个命中可以展开成多个 key。 |
| 输出数据（`OutputData`） | 一条经过输出表达式计算与去重的结果，包含数据源名称、CID、原因码、key、标签和时间戳；`Ext` 来自规则 `Data` 指定的事件字段。 |
| 输出目标（`SendTo`） | 异步投递时用于查找已注册 Output 的逻辑名称，例如 `file` 或 `risk-kafka`；具体文件路径或 Kafka topic 由 Output 实现决定。 |
| 去重（`UniqueType` / `Expire`） | 在输出前使用指定存储判断同一日期、CID、key 类型、key 和原因码是否已输出，减少重复结果；实际原子性和过期行为由存储实现决定。未找到对应存储时当前实现直接放行。 |
| 输出标签（`TagCode` / `IsGlobal`） | `PushMapping` 根据 CID 和原因码映射标签码；`PushGlobal` 用于判断该标签是否为全局标签，供结果消费方区分。 |

### 事件时间与处理时间

`SyncCalculate` 和 `ASyncCalculate` 接收 Unix 秒或毫秒级事件时间戳；映射阶段将其归一化为毫秒并生成 `TheDate`。早于 2000-01-01 00:00:00 UTC 的事件时间（包括 0、负数和几十这样的异常值）统一使用当前时间。秒级时间戳还不能晚于当前时间；毫秒级时间戳只检查下限，因此未来时间的秒、毫秒输入行为不同。内置 JSON 解码器当前返回的时间戳为 0，因此使用它时默认按处理时的当前时间确定日期。

`OutputData` 中的 `DataTimestamp` 是归一化后的事件时间；`StartTimestamp` 是事件进入映射阶段的处理时间；`Timestamp` 和 `EndTimestamp` 在生成输出结果时记录。它们均以 Unix 毫秒表示，用途不同：前者用于区分事件发生时间，后者用于观察处理和输出时刻。

例如：业务输入 `user_id=user-123`，规则令 `Cid` 表达式返回 `'payment'`、原因码为 `HIGH_AMOUNT`、输出 key 为该用户 ID，则结果可以表示为：**数据业务方 `payment` 的用户 `user-123` 命中 `HIGH_AMOUNT`**。不同业务方可使用不同 CID 区分结果和去重范围。

## 安装与环境

需要 Go 1.26 或更高版本。本仓库在 `go.mod` 中建议使用 `go1.26.12` 工具链。

```bash
go get github.com/jinglov/gorules-engine
```

文件上传、TOML 规则编辑、CSV 数据源及内存存储示例见 [gorules-demo](https://github.com/jinglov/gorules-demo)。demo 的配置加载和 HTTP 服务属于 demo，不是本库内置功能。

## 快速开始：同步计算

以下代码无需 Kafka 或 Redis。`StartSource` 的第二个参数传入非 nil 的空切片以保留原始字段名；设置 `Expire: -1` 禁用输出去重。

```go
package main

import (
    "fmt"
    "time"

    engine "github.com/jinglov/gorules-engine"
    "github.com/jinglov/gorules-engine/datasource"
    "github.com/jinglov/gorules-engine/processor"
    "github.com/jinglov/gorules-engine/rengine"
    "github.com/jinglov/gorules-engine/ruler"
)

func main() {
    saverFilter := rengine.NewFilterEngine("example_saver", false, true)
    saverExec := rengine.NewExecEngine("example_exec", true)
    ruleEngine := rengine.NewFilterEngine("example_rule", true, true)
    re := engine.NewRulesEngine("example", saverFilter, saverExec, ruleEngine, 16, 16, 16)

    if err := re.StartSource(nil, []*datasource.DataMapping{}); err != nil {
        panic(err)
    }
    re.StartSaver(nil, 1)
    re.StartRuler([]*ruler.Rule{{
        ReasonCode: "HIGH_AMOUNT",
        Filter:     "gte(getSrc('amount'), '10000')",
        Cid:        "'demo'",
        Data:       []string{"user_id", "amount"},
        Output:     []string{"user_id"},
        Expire:     -1,
    }}, 1)
    re.StartOutput(map[string]*processor.OutputRule{
        "user_id": {KeyType: "user", Exec: "getSrc('user_id')"},
    }, "", 1, &processor.PushConfig{})
    defer re.Exit()

    results, err := re.SyncCalculate(time.Now().Unix(), map[string]string{
        "user_id": "user-123",
        "amount":  "12000",
    })
    if err != nil {
        panic(err)
    }
    for _, result := range results {
        fmt.Printf("reason=%s key=%s\n", result.ReasonCode, result.Key)
    }
}
```

启动 `StartSaver`、`StartRuler` 和 `StartOutput` 时的整数表示 worker 数量；传入非正数时组件使用一个 worker。每个规则引擎名称会用于 Prometheus 指标名，同一进程中创建多个规则引擎时应使用不同且合法的指标名称。

## 字段映射与 Saver

`datasource.DataMapping` 的 `Source` 指向输入字段，`Destination` 指向引擎使用的字段。配置非空映射时只复制匹配且非空的字段；空映射保留输入中的非空字段。多个映射指向同一目标时，先出现的非空值优先。

Saver 在规则过滤前执行。`Filter` 使用 Saver 过滤引擎；命中后 `Exec` 使用执行引擎，可调用写入存储的函数。若执行结果非空、非引擎内部 false 且 `ResDataKey` 非空，结果会写回当前事件，供后续规则使用：

```go
savers := []*saver.Saver{{
    Filter:     "eq(getSrc('status'), 'failed')",
    Exec:       "storeaddvalueexp('1d', concat('failures:', getSrc('user_id')), '1')",
    ResDataKey: "_failure_count",
}}
re.StartSaver(savers, 1)
```

上述片段需要导入 `github.com/jinglov/gorules-engine/saver`，并事先初始化支持相应操作的存储。完整函数与有效期说明见[存储函数](doc/funcs/store.md)。

## 规则和输出结果

`ruler.Rule` 的主要字段：

| 字段 | 作用 |
| --- | --- |
| `Filter` | 规则过滤表达式 |
| `Cid` | 计算结果 CID 的表达式 |
| `ReasonCode` / `ReasonExp` | 静态原因码 / 动态原因码表达式；可同时使用 |
| `Data` | 命中后复制到输出阶段的数据字段，也会进入结果 `Ext` |
| `Output` | 引用 `processor.OutputRule` 的名称，用于计算输出 key |
| `SendTo` | 异步输出时注册的 Output 逻辑名称 |
| `UniqueType` / `Expire` | 去重存储名称 / 过期秒数；`-1` 不去重，`0` 默认 86400 秒 |

**注意**：`Data` 要包含输出表达式依赖的字段。遗漏可能导致输出 key 为空、结果被跳过，或 `Ext` 缺少字段。`OutputRule.Exec` 可以产生多个 key，一个命中也可能展开成多条 `OutputData`。

表达式使用单引号表示字符串，可嵌套函数，例如 `and(neq(getSrc('user_id'), ''), gte(getSrc('amount'), '10000'))`。函数名称不区分大小写。完整说明见[函数文档](doc/funcs.md)。

## 异步计算与输出

`ASyncCalculate(timestamp, fields)` 将数据送入处理通道；返回 nil 只表示已进入通道，**不表示计算或投递完成**。异步结果通过 `Rule.SendTo` 找到注册的 Output；同步 `SyncCalculate` 直接返回结果，不调用 Output。当前 API 不提供单条数据或任务的完成通知。

```go
import "github.com/jinglov/gorules-engine/output"

type MyOutput struct{}

func (MyOutput) Send(data *output.OutputData) error {
    // 自行投递结果；调用方应将 data 和 data.Ext 视为只读。
    return nil
}

if err := output.Register("my-output", MyOutput{}); err != nil {
    // 处理注册错误
}
// 将对应 ruler.Rule.SendTo 设为 "my-output"。
// err := re.ASyncCalculate(time.Now().Unix(), fields)
```

Output 实现必须支持并发调用；自身负责重试和生命周期，引擎不会重试。最终发送失败或目标未注册时引擎记录日志及 `go_rules_output_delivery_total` 指标。调用方应先停止引擎，再关闭共享的 Output。

### Kafka 输出

```go
kafkaOut, err := output.NewKafkaOutput([]string{"localhost:9092"}, "risk-results", nil)
if err != nil {
    // 处理连接或配置错误
}
if err := output.Register("risk-kafka", kafkaOut); err != nil {
    // 处理注册错误并关闭 kafkaOut
}
// 将规则 SendTo 配为 "risk-kafka"。
// 先调用 re.Exit() 并等待 worker 结束，再调用 kafkaOut.Close()。
```

Kafka Output 将每条结果序列化为 JSON，使用 Sarama 同步 Producer 等待确认或最终失败；重试由 Sarama 配置负责。默认配置要求所有同步副本确认；可以传入 `*sarama.Config` 配置 Kafka 版本、认证和重试。关闭操作不能与发送并发。

## 扩展点与限制

| 能力 | 扩展方式 | 内置实现 / 注意事项 |
| --- | --- | --- |
| 解码器 | 实现 `decode.Decoder`，调用 `decode.RegisterDecoder` | 内置 `json`；选择名称时需配置有效解码器或设置默认解码器 |
| 数据库 | 实现 `db.DB`，调用 `db.RegisterDb` 和 `db.InitDB` | 内置 `redis`、`redisp`；`DBConf` 接收调用方创建的连接 |
| 规则函数 | 实现 `funcs.IFun` 和对应的执行接口，通过 `rengine.Engine.Register` 注册 | 内置比较、转换、源数据及存储函数 |
| 输出目标 | 实现 `output.Output`，调用 `output.Register` | 提供 Kafka Output；目标名称对应规则 `SendTo` |
| 数据源 | 实现 `datasource.DataSource` | `StartSource` 当前仅按配置创建内置 Kafka 数据源，没有外部注册/注入入口 |

内置 JSON 解码器支持基础类型和有限层数的嵌套对象，不处理数组；当前实现返回的事件时间戳为零。Kafka `SourceCfg` 的 `Process` 应大于 0，并配置有效的 `Decoder`。服务抓取指标需要由调用方自行通过 Prometheus HTTP handler 暴露，项目不会自动启动 `/metrics` 服务。

## 测试

```bash
go test ./...
```

全量测试包括 Redis 集成测试，当前测试代码连接本地 `127.0.0.1:6379` 的指定数据库；运行前请准备可用的测试 Redis，避免指向生产数据。Kafka Output 当前有模拟 Producer 的单元测试，尚不等同于真实 Kafka 集成测试。运行 `go vet ./...` 时，现有 `rengine/load.go` 的不可达代码会产生报告。
