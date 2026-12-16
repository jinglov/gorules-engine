# 存储函数

存储函数通过 `db.DB` 接口操作已初始化的数据库。引擎只负责调用接口，去重、原子性、过期与错误行为取决于具体 DB 实现。配置或连接存储前，不应使用依赖存储的规则。

`NewFilterEngine` 注册读取函数；`NewExecEngine` 还注册写入函数，适合在 Saver 的 `Exec` 中使用。列表表示去重集合，列表长度是不同元素的数量；获取列表的函数使用引擎内部分隔符拼接，供输出阶段展开；`delimit` 版本返回指定分隔符连接的字符串。

## 当天数据

这组函数在 key 前添加事件日期（`YYMMDD`），写入有效期为 86400 秒：

| 函数 | 参数 | 作用 |
| --- | --- | --- |
| `storeappendlist(key, item)` | 2 | 向去重列表添加元素 |
| `storegetlist(key)` | 1 | 获取列表 |
| `storegetlistlen(key)` | 1 | 获取列表长度 |
| `storegetlistdelimit(key, separator)` | 2 | 获取指定分隔符连接的列表 |
| `storesetvalue(key, value)` | 2 | 设置值 |
| `storesetnxvalue(key, value)` | 2 | key 不存在时设置 |
| `storeaddvalue(key, value)` | 2 | 增加整数 |
| `storegetvalue(key)` | 1 | 读取值 |
| `storegetreasonlist(cid, keyType, key)` | 3 | 从存储读取该对象的原因码列表 |

## 指定有效期

`exp` 格式是秒或天，例如 `'123s'`、`'10d'`；无效格式转换为 0，具体过期效果由 DB 实现决定。这组函数不自动为 key 添加日期。

| 函数 | 参数 | 作用 |
| --- | --- | --- |
| `storeappendlistexp(exp, key, item)` | 3 | 向去重列表添加元素 |
| `storegetlistexp(key)` | 1 | 获取列表 |
| `storegetlistlenexp(key)` | 1 | 获取列表长度 |
| `storegetlistdelimitexp(key, separator)` | 2 | 获取指定分隔符连接的列表 |
| `storesetvalueexp(exp, key, value)` | 3 | 设置值 |
| `storesetnxvalueexp(exp, key, value)` | 3 | key 不存在时设置 |
| `storeaddvalueexp(exp, key, value)` | 3 | 增加整数 |
| `storegetvalueexp(key)` | 1 | 读取值 |

```text
storeaddvalueexp('1d', concat('failures:', getSrc('user_id')), '1')
gte(storegetvalueexp(concat('failures:', getSrc('user_id'))), '3')
```

## 多天数据

这组函数按事件日期计算日期序号并拼接 key，读取时遍历指定天数；列表跨天去重，数值跨天求和。

| 函数 | 参数 | 作用 |
| --- | --- | --- |
| `storeappendlistdays(days, key, item)` | 3 | 写入当天列表并返回指定天数的去重长度 |
| `storegetlistdays(days, key)` | 2 | 读取指定天数的去重列表 |
| `storegetlistlendays(days, key)` | 2 | 读取指定天数的去重列表长度 |
| `storegetlistdelimitdays(days, key, separator)` | 3 | 获取指定分隔符连接的去重列表 |
| `storeaddvaluedays(days, key, value)` | 3 | 增加当天值并返回指定天数的总和 |
| `storegetvaluedays(days, key)` | 2 | 获取指定天数的总和 |

## 指定数据库

存储函数支持在末尾增加注册的 DB 名称，前提是创建引擎时 `allowDbParam` 为 true，例如 `storegetvalueexp('key', 'redis')`。不指定时使用默认 Row 或 List 数据库。

内置 Redis Pipeline 实现与普通 Redis 的能力不同，尤其读取和返回值；应按具体实现选择函数，不要假设两者语义完全相同。
