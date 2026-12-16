# 条件判断

函数名不区分大小写。比较函数返回引擎内部真值 `"1"` 或假值 `"\x00"`；数值比较先将参数转换为整数，转换失败按 0 处理。

| 函数 | 参数 | 作用 |
| --- | --- | --- |
| `and(a, b, ...)` | 至少 2 个 | 所有参数都不是内部 false 时为真 |
| `or(a, b, ...)` | 至少 2 个 | 任一参数是内部 true 时为真 |
| `eq(a, b, ...)` | 至少 2 个 | 所有参数相同 |
| `neq(a, b)` | 2 个 | 两个字符串不相同 |
| `gt(a, b)` / `gte(a, b)` | 2 个 | 整数大于 / 大于等于 |
| `lt(a, b)` / `lte(a, b)` | 2 个 | 整数小于 / 小于等于 |
| `like(value, part)` | 2 个 | 字符串包含子串 |
| `likeor(value, part, ...)` | 至少 2 个 | 包含任一子串 |
| `in(value, item, ...)` | 至少 2 个 | 与后续任一参数相等 |
| `notin(value, item, ...)` | 至少 2 个 | 与后续所有参数均不相等 |
| `splitin(value, list, separator)` | 3 个 | 拆分 `list` 后检查是否包含 `value` |
| `ltversion(a, b)` / `eqversion(a, b)` / `gtversion(a, b)` | 2 个 | 比较点分版本号，最多比较前三段 |

```text
and(gte(getSrc('amount'), '10000'), neq(getSrc('country'), 'CN'))
splitin('vpn', getSrc('tags'), ',')
ltversion(getSrc('app_version'), '2.0.0')
```

版本比较按各段字符串长度及字典序比较，输入应使用规范的数字版本号。`and` 和 `or` 支持短路及按函数开销调整执行顺序；不要依赖它们的参数求值顺序来执行有副作用的函数。
