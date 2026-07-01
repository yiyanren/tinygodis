//go:build linux

package tinygodis

import (
	"github.com/tidwall/redcon"
	"github.com/yiyanren/tinygodis/internal/bytesconv"
	"github.com/yiyanren/tinygodis/internal/resp"
)

func scanCommand(writer *resp.Writer, args []redcon.RESP) {
	cursor := int(args[0].Int())
	count := 10
	extra := args[1:]

	for len(extra) > 0 {
		arg := bytesconv.B2S(extra[0].Bytes())
		if equalFold(arg, Count) && len(extra) >= 2 {
			count = int(extra[1].Int())
			extra = extra[2:]
		} else {
			writer.WriteError(errSyntax.Error())
			return
		}
	}

	total := len(db.dict.data)
	if cursor >= total {
		cursor = 0
	}

	keys := make([]string, 0, count)
	var idx int
	for key := range db.dict.data {
		if idx < cursor {
			idx++
			continue
		}
		if len(keys) >= count {
			break
		}
		keys = append(keys, key)
		idx++
	}

	nextCursor := 0
	if cursor+len(keys) < total {
		nextCursor = cursor + len(keys)
	}

	writer.WriteArray(2)
	writer.WriteInt(nextCursor)
	writer.WriteAny(keys)
}

func hsetCommand(writer *resp.Writer, args []redcon.RESP) {
	key := args[0].Bytes()
	args = args[1:]
	if len(args)%2 == 1 {
		writer.WriteError(errWrongArguments.Error())
		return
	}
	hmap, err := fetchMap(key, true)
	if err != nil {
		writer.WriteError(err.Error())
		return
	}
	var count int
	for i := 0; i < len(args); i += 2 {
		field := args[i].String()
		value := args[i+1].Bytes()
		if hmap.Set(field, value) {
			count++
		}
	}
	writer.WriteInt(count)
}

func hgetCommand(writer *resp.Writer, args []redcon.RESP) {
	key := args[0].Bytes()
	field := bytesconv.B2S(args[1].Bytes())
	hmap, err := fetchMap(key)
	if err != nil {
		writer.WriteError(errWrongType.Error())
		return
	}
	value, ok := hmap.Get(field)
	if ok {
		writer.WriteBulk(value)
	} else {
		writer.WriteNull()
	}
}

func hdelCommand(writer *resp.Writer, args []redcon.RESP) {
	key := args[0].Bytes()
	fields := args[1:]
	hmap, err := fetchMap(key)
	if err != nil {
		writer.WriteError(err.Error())
		return
	}
	var count int
	for _, field := range fields {
		if hmap.Remove(bytesconv.B2S(field.Bytes())) {
			count++
		}
	}
	writer.WriteInt(count)
}

func hgetallCommand(writer *resp.Writer, args []redcon.RESP) {
	key := args[0].Bytes()
	hmap, err := fetchMap(key)
	if err != nil {
		writer.WriteError(err.Error())
		return
	}
	writer.WriteArray(hmap.Len() * 2)
	hmap.Scan(func(key string, value []byte) {
		writer.WriteBulkString(key)
		writer.WriteBulk(value)
	})
}

func lpushCommand(writer *resp.Writer, args []redcon.RESP) {
	key := args[0].Bytes()
	ls, err := fetchList(key, true)
	if err != nil {
		writer.WriteError(err.Error())
		return
	}
	if len(args[1:]) == 1 {
		ls.LPush(bytesconv.B2S(args[1].Bytes()))
	} else {
		keys := make([]string, 0, len(args)-1)
		for _, arg := range args[1:] {
			keys = append(keys, bytesconv.B2S(arg.Bytes()))
		}
		ls.LPush(keys...)
	}
	writer.WriteInt(ls.Len())
}

func rpushCommand(writer *resp.Writer, args []redcon.RESP) {
	key := args[0].Bytes()
	ls, err := fetchList(key, true)
	if err != nil {
		writer.WriteError(err.Error())
		return
	}
	if len(args[1:]) == 1 {
		ls.RPush(bytesconv.B2S(args[1].Bytes()))
	} else {
		keys := make([]string, 0, len(args)-1)
		for _, arg := range args[1:] {
			keys = append(keys, bytesconv.B2S(arg.Bytes()))
		}
		ls.RPush(keys...)
	}
	writer.WriteInt(ls.Len())
}

func lpopCommand(writer *resp.Writer, args []redcon.RESP) {
	key := args[0].Bytes()
	ls, err := fetchList(key)
	if err != nil {
		writer.WriteError(err.Error())
		return
	}
	val, ok := ls.LPop()
	if ok {
		writer.WriteBulkString(val)
	} else {
		writer.WriteNull()
	}
}

func rpopCommand(writer *resp.Writer, args []redcon.RESP) {
	key := args[0].Bytes()
	ls, err := fetchList(key)
	if err != nil {
		writer.WriteError(err.Error())
		return
	}
	val, ok := ls.RPop()
	if ok {
		writer.WriteBulkString(val)
	} else {
		writer.WriteNull()
	}
}

func lrangeCommand(writer *resp.Writer, args []redcon.RESP) {
	key := args[0].Bytes()
	start := int(args[1].Int())
	stop := int(args[2].Int())

	ls, err := fetchList(key)
	if err != nil {
		writer.WriteError(err.Error())
		return
	}

	count := ls.RangeCount(start, stop)
	writer.WriteArray(count)
	ls.Range(start, func(data []byte) (stop bool) {
		if count == 0 {
			return true
		}
		count--
		writer.WriteBulk(data)
		return false
	})
}
