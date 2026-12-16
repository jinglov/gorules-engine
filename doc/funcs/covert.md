# 数据转换

表达式参数和返回值均为字符串。整数转换失败通常按 0 处理；需要保留小数时应自行确定缩放方式。

| 函数 | 参数 | 作用 |
| --- | --- | --- |
| `len(value)` | 1 个 | 字符串的**字节数** |
| `sum(a, b, ...)` | 至少 2 个 | 整数求和 |
| `subtract(a, b)` | 2 个 | 整数减法 |
| `multiply(a, b, ...)` | 至少 2 个 | 整数乘法 |
| `div(a, b)` | 2 个 | 整数除法，向零截断；除数为 0 返回内部 false |
| `concat(a, b, ...)` | 至少 2 个 | 拼接字符串 |
| `split(value, separator, index)` | 3 个 | 拆分后取索引；从 0 开始，负数从末尾计数，越界返回空字符串 |
| `upper(value)` / `lower(value)` | 1 个 | 转大写 / 小写 |
| `left(value, n)` / `right(value, n)` | 2 个 | 按**字节**取左 / 右部分；负数表示去掉另一端的相应字节 |
| `trimspace(value)` | 1 个 | 移除字符串两端空白 |
| `hash(value)` | 1 个 | Murmur3 128 位哈希，返回十六进制字符串 |
| `dttounix(value)` | 1 个 | 日期时间转 Unix 秒；空值、`0` 或内部 false 使用当前时间 |
| `todate(value)` | 1 个 | Unix 秒转本地日期 `YYYY-MM-DD` |

```text
sum('100', '20')                       # 120
split('a,b,c', ',', '-1')              # c
left('abc', '1')                       # a
right('abc', '-1')                     # bc
trimspace('  alice  ')                 # alice
```

`dttounix` 支持带时区的 `2006-01-02T15:04:05-07:00` 和本地时区的 `2006-01-02 15:04:05`；无法解析时返回内部 false。`todate` 参数不是有效整数时按 Unix 时间戳 0 处理；日期受运行环境本地时区影响。
