# 源数据操作

| 函数 | 参数 | 作用 |
| --- | --- | --- |
| `getsrc(key, ...)` | 至少 1 个 | 从当前数据依次查找字段，返回第一个非空值；找不到返回空字符串 |
| `setsrc(key, value)` | 2 个 | 设置当前数据字段，返回内部 true |

```text
getSrc('user_id', 'account_id')
setSrc('_category', 'review')
```

`setsrc` 会修改当前事件数据。表达式可短路或调整参数执行顺序，因此不要依赖 `and` / `or` 中的调用顺序来完成有副作用的赋值。规则命中后只有 `Rule.Data` 中列出的字段会进入输出阶段和结果的 `Ext`。
