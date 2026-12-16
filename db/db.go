package db

import (
	"github.com/jinglov/gomisc/drivers"
	"github.com/omigo/log"
)

var (
	//
	// RowDefault     = "redis"
	// ListDefault    = "aerospike"
	// DuplicateStore = "aerospike"
	RowDefault, ListDefault, DuplicateStore DB
)

type DBConf struct {
	ListDefault      string
	RowDefault       string
	DuplicateDefault string
	PipeBatch        int
	PipeProcess      int
	Aerospike        *drivers.AsStore
	Redis            *drivers.Redis
}

// DB 是规则函数及输出去重使用的存储接口。自定义实现通过 RegisterDb 注册，
// 并由 InitDB 调用 Init；同一实例可能被多个处理 worker 并发调用，需自行
// 保证并发安全。key 和 value 由调用方构造；exp 以秒为单位，具体过期行为
// 取决于实现。接口没有 error 返回值，实现需自行记录或处理存储故障。
//
// 接口允许不同后端提供不同能力：内置 redisp 为异步 Pipeline，部分方法
// 不支持读取或不能同步返回写入结果；调用方应按实现的实际语义选择后端。
type DB interface {
	// Init 使用共享配置初始化实例，返回是否可用；Stop 释放或停止实例。
	Init(cfg DBConf) bool
	Stop()

	// AppendList 将 value 加入 key 对应的去重集合；同步实现通常在新增时
	// 返回集合长度，重复或失败时返回 0。GetList 和 GetListLen 读取集合。
	AppendList(key, value string, exp int) int
	GetList(key string) []string
	GetListLen(key string) int

	// Set 设置字符串，通常以 1 表示成功、0 表示失败；SetNx 仅在 key 不
	// 存在时设置，返回是否设置成功；Add 增加整数并返回结果；Get 读取值。
	// 零值、空字符串或 false 也可能表示失败，无法仅凭返回值区分所有情况。
	Set(key, value string, exp int) int
	SetNx(key, value string, exp int) bool
	Add(key string, value, exp int) int
	Get(key string) string

	// UniqueOutput 判断并记录指定日期、CID、对象和原因码的输出，true 表示
	// 本次应输出；GetReasonList 返回对应对象已记录的原因码。
	UniqueOutput(exp int, theDate, cid, keyType, key, reason string) bool
	GetReasonList(theDate, cid, keyType, key string) []string
}

var dbs = make(map[string]DB, 2)

// GetDb 按名称查找全局注册的数据库；未找到时记录日志并返回 nil。
func GetDb(name string) DB {
	if db, ok := dbs[name]; ok {
		return db
	}
	log.Error("db " + name + " not register.")
	return nil
}

// RegisterDb 将数据库实例注册到进程级注册表；应在 InitDB 和并发处理前
// 调用。重复名称会记录错误并覆盖原实例，注册表不支持并发修改。
func RegisterDb(name string, db DB) {
	if _, ok := dbs[name]; ok {
		log.Errorf("db:% is duplicate register.", name)
	}
	dbs[name] = db
}

// InitDB 初始化已注册的数据库，并根据配置设置默认 Row、List 和去重存储。
// 未能选择默认值时会尝试回退到已注册的 redis 或 aerospike 实例；应在
// 并发执行规则前完成初始化，并由调用方确认实际后端可用。
func InitDB(cfgs DBConf) {
	for name, db := range dbs {
		if ok := db.Init(cfgs); ok {
			if name == cfgs.RowDefault {
				RowDefault = GetDb(name)
			}
			if name == cfgs.ListDefault {
				ListDefault = GetDb(name)
			}
			if name == cfgs.DuplicateDefault {
				DuplicateStore = GetDb(name)
			}
		}
	}
	if RowDefault == nil {
		RowDefault = GetDb("redis")
	}
	if ListDefault == nil {
		ListDefault = GetDb("aerospike")
	}
	if DuplicateStore == nil {
		DuplicateStore = GetDb("aerospike")
	}
	if RowDefault == nil {
		RowDefault = GetDb("aerospike")
	}
	if ListDefault == nil {
		ListDefault = GetDb("redis")
	}
	if DuplicateStore == nil {
		DuplicateStore = GetDb("redis")
	}
}

// Stop 调用所有已注册实例的 Stop；实现是否允许重复调用取决于具体后端。
func Stop() {
	for _, db := range dbs {
		db.Stop()
	}
}
