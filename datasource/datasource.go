package datasource

import (
	"errors"
	"github.com/jinglov/gorules-engine/channel"
	"github.com/omigo/log"
	"time"
)

func makeDataSource(name string, s *SourceCfg) (DataSource, error) {
	switch s.Type {
	case "kafka":
		return NewKafkaDatasource(name, s)
	}
	return nil, nil
}

type SourceCfg struct {
	Type              string
	ConsumerGroupName string
	Brokers           []string
	Topics            []string
	Version           string
	Process           int
	Decoder           string
}

// DataSource 向引擎输入通道提供事件。当前内置实现为 Kafka；
// RulesEngine.StartSource 的工厂尚无自定义数据源注册或注入入口。
//
// Start 启动消费及处理，将原始数据解码并按 mapping 转为 channel.Input，
// 再发送到 input.IChan。可使用 input.Pool 和 DoMapping；发送成功后消息
// 所有权转交引擎，发送失败或放弃发送时应归还对象池。input 和其通道可能被
// 引擎或其他数据源共享，数据源不应关闭它们。启动失败通过 error 返回。
//
// Stop 停止接收并等待自身 worker 退出；调用方应确保下游仍在消费，避免
// worker 因阻塞发送而无法退出。Destory（保留原有拼写）用于释放额外资源；
// DataSources.Exit 按 Stop、Destory 顺序调用。接口没有错误返回值，具体
// 实现应自行处理关闭错误；调用方不应假定重复 Stop 一定安全。
type DataSource interface {
	Start(input *channel.Channel, mapping []*DataMapping) error
	Stop()
	Destory()
}

type DataSources struct {
	Name    string
	Source  []DataSource
	Mapping []*DataMapping
}

func NewDataSources(name string, cfgs []*SourceCfg, mapping []*DataMapping) (*DataSources, error) {
	res := &DataSources{
		Name:    name,
		Source:  make([]DataSource, 0, len(cfgs)),
		Mapping: mapping,
	}
	for _, s := range cfgs {
		kds, err := makeDataSource(name, s)
		if err != nil {
			log.Errorf("soureName: %s,err: %s", name, err)
			return res, err
		}
		if kds != nil {
			res.Source = append(res.Source, kds)
		}
	}
	return res, nil
}

func (dses *DataSources) Start(input *channel.Channel) error {
	for _, s := range dses.Source {
		err := s.Start(input, dses.Mapping)
		if err != nil {
			log.Error(err)
			return err
		}
	}
	log.Infof("start %s datasource ok...", dses.Name)
	return nil
}

func (dses *DataSources) Stop() error {
	for _, s := range dses.Source {
		s.Stop()
	}
	log.Infof("stop %s datasource ok...", dses.Name)
	return nil
}

func (dses *DataSources) Exit() error {
	for _, s := range dses.Source {
		s.Stop()
		s.Destory()
	}
	log.Infof("exit %s datasource ok...", dses.Name)
	return nil
}

// DoMapping 将 m 的非空值复制到 im，设置接收时间并根据秒或毫秒时间戳
// 生成日期。mapping 为空时保留原字段名；非空时只复制列出的字段，同一目标
// 优先保留第一个非空值。m 或 im 为 nil 时返回错误；调用前须确保 im.Data
// 不含上条消息的数据（通过 InputPool.Get 获取的对象会被重置）。
func DoMapping(timestamp int64, m map[string]string, mapping []*DataMapping, im *channel.Input) error {
	if im == nil || m == nil {
		return errors.New("channel or msg is nil")
	}
	if im.Data == nil {
		im.Data = make(map[string]string, len(mapping))
	}
	im.TimeStamp = timestamp
	// 兼容无mapping的数据源
	if len(mapping) > 0 {
		for _, f := range mapping {
			if im.Data[f.Destination] == "" && m[f.Source] != "" {
				im.Data[f.Destination] = m[f.Source]
			}
		}
	} else {
		for k, v := range m {
			if v != "" {
				im.Data[k] = v
			}
		}
	}
	im.TimeStart = time.Now()
	im.GenTheDate()
	return nil
}
