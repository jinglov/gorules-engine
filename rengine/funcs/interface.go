package funcs

import (
	"reflect"
	"strconv"
	"time"
)

// IFun 是规则函数的基本接口。Label 返回注册名称，必须使用小写；解析器会
// 将表达式中的函数名转为小写。同一个 Engine 内名称不得重复。函数还须实现
// IDFun、IMFun 或 ISFun 中一种执行接口，通过 Engine.Register 注册。
// 同一函数实例可能被并发调用，实现应保证并发安全。
type IFun interface {
	// Label 返回小写函数名。
	Label() string
}

// IDFun 是 Exec 只接收字符串参数的函数执行接口；实现仍可访问外部资源。
// 普通函数的参数按表达式顺序传入；同时实现 IOrder 的函数可能收到重排后的
// 参数或中间结果。返回值为
// 字符串；布尔函数应使用 True 和 False。空结果会在解析器中转为 False。
// 实现不应在返回后保留或修改 args；同一实例可能被并发调用。
type IDFun interface {
	// Exec 执行函数并返回字符串结果。
	Exec(args ...string) string
}

// IMFun 是需要访问当前事件字段的函数执行接口。m 属于当前事件，允许
// 读取或按函数语义修改；调用返回后不得继续持有或异步修改 m 或 args，
// 因为事件数据和解析器对象会被复用。
type IMFun interface {
	// 函数执行体
	Exec(m map[string]string, args ...string) string
}

// ISFun 是需要事件日期的函数执行接口。thedate 格式为本地日期 YYMMDD，
// 通常用于带日期的存储键；实现不应在返回后持有或修改 args。
type ISFun interface {
	// 函数执行体
	Exec(thedate string, args ...string) string
}

// IHeight 标记无 IO 的高性能函数，供解析器在处理 IOrder 函数时识别和
// 优化执行顺序；执行过程中包含 IO 的函数不应实现此接口。
type IHeight interface {
	Height()
}

// IOrder 标记允许分组、重排参数并在中间结果确定后短路的函数。
// 实现应确保部分参数先计算、再与剩余参数合并不会改变结果，不应依赖参数
// 的副作用或求值顺序。OrderRes 返回可直接终止后续计算的中间结果。
// IOrder 与 IMustValue 在设计上互斥；注册时不会强制检查，由实现方保证。
type IOrder interface {
	// OrderRes 返回无需继续计算剩余参数的结果。
	OrderRes() string
}

// IArgc 声明固定参数个数，用于解析和执行时检查。若同时实现 IDb 且
// Engine.AllowDbParam 为 true，还允许在末尾增加一个数据库名称参数。
type IArgc interface {
	// 返回参数个数
	Argc() int
}

// IArgcs 声明允许的参数个数集合，在规则解析时检查。
type IArgcs interface {
	Argcs() []int
}

// IArgcMin 声明最少参数个数，在规则解析时检查。
type IArgcMin interface {
	ArgcMin() int
}

// IMustValue 声明必须为固定值（字面量）的参数位置，索引从 0 开始，仅在
// 规则解析时检查，计算时不再检查。该接口与 IOrder 在设计上互斥；注册时
// 不会强制检查，实现方应确保不同时实现两者，并返回有效的参数位置。
type IMustValue interface {
	MustValue() []int
}

// ICache 标记可按函数名和参数缓存结果的函数。仅在 Engine 启用 storeCache
// 时生效，缓存存放于当前事件 map；实现应确保同一事件中相同参数的结果稳定。
type ICache interface {
	Cache()
}

// IDb 标记支持可选数据库名称参数的存储函数；仅当 Engine.AllowDbParam
// 为 true 时，固定参数函数才允许在末尾多传一个数据库名称。
type IDb interface {
	DbFunc()
}

var HeightType = reflect.TypeOf((*IHeight)(nil)).Elem()
var OrderType = reflect.TypeOf((*IOrder)(nil)).Elem()
var DFunType = reflect.TypeOf((*IDFun)(nil)).Elem()
var MFunType = reflect.TypeOf((*IMFun)(nil)).Elem()
var SFunType = reflect.TypeOf((*ISFun)(nil)).Elem()
var ArgcType = reflect.TypeOf((*IArgc)(nil)).Elem()
var ArgcMinType = reflect.TypeOf((*IArgcMin)(nil)).Elem()
var ArgcsType = reflect.TypeOf((*IArgcs)(nil)).Elem()
var MustValueType = reflect.TypeOf((*IMustValue)(nil)).Elem()
var CacheType = reflect.TypeOf((*ICache)(nil)).Elem()
var DbType = reflect.TypeOf((*IDb)(nil)).Elem()

const (
	True       = "1"
	False      = "\x00"
	DELIMIT    = "\x1e"
	DayType    = 'd'
	SecondType = 's'
	DAY        = 86400
)

func ToInt(s string) int {
	if s == False {
		return 0
	}
	num, _ := strconv.Atoi(s)
	return num
}
func ToString(i int) string {
	return strconv.Itoa(i)
}

func BToString(b bool) string {
	if b {
		return True
	}
	return False
}

// 支持 2 种
// 123s， 123秒
// 123d, 123天
func ParseExp(arg string) int {
	if len(arg) == 0 {
		return 0
	}
	switch arg[len(arg)-1] {
	case DayType:
		return ToInt(arg[:len(arg)-1]) * DAY
	case SecondType:
		return ToInt(arg[:len(arg)-1])
	default:
		return 0
	}
}

func GetDayInt(thedate string) int {
	var tm time.Time
	if thedate == "" {
		tm = time.Now()
	} else {
		var err error
		tm, err = time.ParseInLocation("060102", thedate, time.Local)
		if err != nil {
			tm = time.Now()
		}
	}
	_, offset := tm.Zone()
	return int((tm.Unix() + int64(offset)) / 86400)
}
