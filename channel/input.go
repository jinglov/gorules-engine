package channel

import (
	"time"
)

type Input struct {
	Data      map[string]string
	TimeStamp int64
	TimeStart time.Time
	TheDate   string
}

var (
	// 秒和毫秒的可信下限均为 2000-01-01 00:00:00 UTC。
	MinTimestampS = int64(946_684_800)
	MinTimestampM = int64(946_684_800_000)
)

// GenTheDate 将可信事件时间统一为 Unix 毫秒，并生成本地日期 YYMMDD。
// 秒或毫秒早于 2000 年的可信下限时，使用当前时间。秒级时间戳不能晚于当前时间；
// 毫秒级时间戳只检查下限。
func (ipt *Input) GenTheDate() {
	// 最常见的可信毫秒时间戳直接使用，无需单位转换。
	if ipt.TimeStamp >= MinTimestampM {
		ipt.TheDate = time.UnixMilli(ipt.TimeStamp).Format("060102")
		return
	}

	// 秒级时间戳必须在可信下限与当前时间之间，其余值使用当前时间。
	now := time.Now()
	if ipt.TimeStamp >= MinTimestampS && ipt.TimeStamp <= now.Unix() {
		ipt.TimeStamp *= 1000
	} else {
		ipt.TimeStamp = now.UnixMilli()
	}
	ipt.TheDate = time.UnixMilli(ipt.TimeStamp).Format("060102")
}

func (ipt *Input) reset() *Input {
	ipt.TimeStamp = 0
	ipt.TheDate = ""
	for k := range ipt.Data {
		delete(ipt.Data, k)
	}
	return ipt
}
