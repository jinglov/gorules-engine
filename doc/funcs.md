# 内置规则函数

规则表达式由函数调用、单引号字符串和嵌套表达式组成，函数名不区分大小写。例如：

```text
and(neq(getSrc('user_id'), ''), gte(getSrc('amount'), '10000'))
```

函数传递的是字符串；数值函数会尝试转换为整数，不能转换时通常按 0 处理。引擎内部真值是 `"1"`，假值是单个 NUL 字符 `"\x00"`，**不是文本 `"0"`**；不要依赖将 `"0"` 当成内部 false。解析时空字符串也会被当作内部 false 处理。

- [条件判断](funcs/action.md)
- [数据转换](funcs/covert.md)
- [源数据操作](funcs/data.md)
- [数据库操作](funcs/store.md)

`NewFilterEngine` 注册通用函数和存储读取函数；`NewExecEngine` 还注册存储写入函数，因此 Saver 的 `Exec` 可使用写入函数。实际允许的参数还受创建引擎时 `allowDbParam` 配置影响。
