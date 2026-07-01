//go:build linux

package tinygodis

import (
	"fmt"
	"os"
	"time"

	"github.com/tidwall/mmap"
	"github.com/yiyanren/tinygodis/internal/iface"
)

type Rdb struct{}

func NewRdb() *Rdb {
	return &Rdb{}
}

func (r *Rdb) SaveDB() (err error) {
	fname := fmt.Sprintf("%s.rdb", time.Now().Format(time.RFC3339))
	fs, err := os.Create(fname)
	if err != nil {
		return err
	}

	writer := iface.NewWriter(make([]byte, 0, KB))
	writer.WriteUint64(uint64(len(db.dict.data)))
	for k, v := range db.dict.data {
		objectType := getObjectType(v)
		writer.WriteUint8(uint8(objectType))
		ttl := db.dict.expire[k]
		writer.WriteVarint(int(ttl))
		writer.WriteString(k)

		switch objectType {
		case TypeString:
			writer.WriteBytes(v.([]byte))
		case TypeInteger:
			writer.WriteVarint(v.(int))
		default:
			v.(iface.Encoder).WriteTo(writer)
		}
	}

	_, err = fs.Write(writer.Bytes())
	if err != nil {
		return err
	}
	err = fs.Close()
	if err != nil {
		return err
	}
	return os.Rename(fname, configGetDbFileName())
}

func (r *Rdb) LoadDB() error {
	data, err := mmap.Open(configGetDbFileName(), false)
	if len(data) == 0 {
		return nil
	}
	if err != nil {
		return err
	}

	rd := iface.NewReader(data)
	n := rd.ReadUint64()
	for range n {
		objectType := rd.ReadUint8()
		ttl := rd.ReadVarint()
		key := rd.ReadString()

		switch ObjectType(objectType) {
		case TypeString:
			db.dict.SetWithTTL(key, rd.ReadBytes(), ttl)
		case TypeInteger:
			db.dict.SetWithTTL(key, int(rd.ReadVarint()), ttl)
		default:
			val := type2c[ObjectType(objectType)]()
			if val == nil {
				panic(fmt.Sprintf("unknown object type: %v", objectType))
			}
			val.ReadFrom(rd)
			db.dict.SetWithTTL(key, val, ttl)
		}
	}
	return nil
}
