//go:build linux

package tinygodis

import (
	"github.com/dustin/go-humanize"
	"github.com/redis/go-redis/v9"
	"github.com/yiyanren/tinygodis/internal/hash"
	"github.com/yiyanren/tinygodis/internal/iface"
	"github.com/yiyanren/tinygodis/internal/list"
	"github.com/yiyanren/tinygodis/internal/zset"
)

type ObjectType byte

const (
	TypeUnknown ObjectType = iota
	TypeString
	TypeInteger
	TypeMap
	TypeSet
	TypeZipSet
	TypeList
	TypeZSet
	TypeZipZSet
)

const (
	KeepTTL     int64 = redis.KeepTTL
	KeyNotExist int64 = -2
)

const (
	KB = humanize.Byte
	MB = humanize.MiByte
)

var type2c = map[ObjectType]func() iface.Encoder{
	TypeMap:     func() iface.Encoder { return hash.New() },
	TypeSet:     func() iface.Encoder { return hash.NewSet() },
	TypeZipSet:  func() iface.Encoder { return hash.NewZipSet() },
	TypeList:    func() iface.Encoder { return list.New() },
	TypeZSet:    func() iface.Encoder { return zset.New() },
	TypeZipZSet: func() iface.Encoder { return zset.NewZipZSet() },
}
