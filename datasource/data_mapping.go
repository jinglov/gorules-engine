package datasource

// DataMapping 将输入 map 的 Source 字段映射到引擎数据的 Destination 字段。
// 非空映射列表只复制列出的非空字段；多个来源映射到同一目标时，按列表
// 顺序使用第一个非空值。空映射列表保留所有非空输入字段及原字段名。
type DataMapping struct {
	Source      string
	Destination string
}
