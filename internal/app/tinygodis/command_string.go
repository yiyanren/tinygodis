//go:build linux

package tinygodis

import (
	"bytes"
	"fmt"
	"strconv"
	"time"

	"github.com/tidwall/redcon"
	"github.com/yiyanren/tinygodis/internal/bytesconv"
	"github.com/yiyanren/tinygodis/internal/hash"
	"github.com/yiyanren/tinygodis/internal/list"
	"github.com/yiyanren/tinygodis/internal/resp"
	"github.com/yiyanren/tinygodis/internal/zset"
)

func setCommand(writer *resp.Writer, args []redcon.RESP) {
	key := bytesconv.B2S(args[0].Bytes())
	extra := args[2:]
	var ttl int64

	_, ttl = db.dict.Get(key)
	if ttl == KeyNotExist {
		key = args[0].String()
	}

	for len(extra) > 0 {
		arg := bytesconv.B2S(extra[0].Bytes())
		if equalFold(arg, EX) && len(extra) >= 2 {
			n := extra[1].Int()
			ttl = time.Now().Add(time.Duration(n) * time.Second).UnixNano()
			extra = extra[2:]
		} else if equalFold(arg, PX) && len(extra) >= 2 {
			n := extra[1].Int()
			ttl = time.Now().Add(time.Duration(n) * time.Millisecond).UnixNano()
			extra = extra[2:]
		} else if equalFold(arg, KeepTtl) {
			extra = extra[1:]
			ttl = -1
		} else if equalFold(arg, NX) {
			if _, ttl := db.dict.Get(key); ttl != KeyNotExist {
				writer.WriteNull()
				return
			}
			extra = extra[1:]
		} else {
			writer.WriteError(errSyntax.Error())
			return
		}
	}

	value := bytes.Clone(args[1].Bytes())
	db.dict.SetWithTTL(key, value, ttl)
	writer.WriteString("OK")
}

func incrCommand(writer *resp.Writer, args []redcon.RESP) {
	key := args[0].String()
	object, ttl := db.dict.Get(key)
	if ttl == KeyNotExist {
		object = 0
	}
	switch v := object.(type) {
	case int:
		num := v + 1
		writer.WriteInt(num)
		db.dict.Set(key, num)
	case []byte:
		num, err := strconv.Atoi(bytesconv.B2S(v))
		if err != nil {
			writer.WriteError(errParseInteger.Error())
			return
		}
		num++
		strconv.AppendInt(v[:0], int64(num), 10)
		writer.WriteInt(num)
	default:
		writer.WriteError(errWrongType.Error())
	}
}

func getCommand(writer *resp.Writer, args []redcon.RESP) {
	key := bytesconv.B2S(args[0].Bytes())
	object, ttl := db.dict.Get(key)
	if ttl == KeyNotExist {
		writer.WriteNull()
		return
	}
	switch v := object.(type) {
	case int:
		writer.WriteBulkString(strconv.Itoa(v))
	case []byte:
		writer.WriteBulk(v)
	default:
		writer.WriteError(errWrongType.Error())
	}
}

func delCommand(writer *resp.Writer, args []redcon.RESP) {
	var count int
	for _, arg := range args {
		if db.dict.Delete(bytesconv.B2S(arg.Bytes())) {
			count++
		}
	}
	writer.WriteInt(count)
}

func typeCommand(writer *resp.Writer, args []redcon.RESP) {
	key := bytesconv.B2S(args[0].Bytes())
	object, ttl := db.dict.Get(key)
	if ttl == KeyNotExist {
		writer.WriteString("none")
		return
	}
	switch v := object.(type) {
	case int, []byte:
		writer.WriteString("string")
	case *hash.ZipMap:
		writer.WriteString("hash")
	case *hash.ZipSet, *hash.Set:
		writer.WriteString("set")
	case *list.QuickList:
		writer.WriteString("list")
	case *zset.ZipZSet, *zset.ZSet:
		writer.WriteString("zset")
	default:
		writer.WriteError(fmt.Sprintf("unknown type: %T", v))
	}
}
