//go:build linux

package tinygodis

import (
	"github.com/tidwall/redcon"
	"github.com/yiyanren/tinygodis/internal/bytesconv"
	"github.com/yiyanren/tinygodis/internal/resp"
)

func saddCommand(writer *resp.Writer, args []redcon.RESP) {
	key := args[0].Bytes()
	set, err := fetchSet(key, true)
	if err != nil {
		writer.WriteError(err.Error())
		return
	}
	var count int
	for _, arg := range args[1:] {
		if set.Add(arg.String()) {
			count++
		}
	}
	writer.WriteInt(count)
}

func sremCommand(writer *resp.Writer, args []redcon.RESP) {
	key := args[0].Bytes()
	set, err := fetchSet(key)
	if err != nil {
		writer.WriteError(err.Error())
		return
	}
	var count int
	for _, arg := range args[1:] {
		if set.Remove(bytesconv.B2S(arg.Bytes())) {
			count++
		}
	}
	writer.WriteInt(count)
}

func smembersCommand(writer *resp.Writer, args []redcon.RESP) {
	key := args[0].Bytes()
	set, err := fetchSet(key)
	if err != nil {
		writer.WriteError(err.Error())
		return
	}
	writer.WriteArray(set.Len())
	set.Scan(func(key string) {
		writer.WriteBulkString(key)
	})
}

func spopCommand(writer *resp.Writer, args []redcon.RESP) {
	key := args[0].Bytes()
	set, err := fetchSet(key)
	if err != nil {
		writer.WriteError(err.Error())
		return
	}
	member, ok := set.Pop()
	if ok {
		writer.WriteBulkString(member)
	} else {
		writer.WriteNull()
	}
}

func zaddCommand(writer *resp.Writer, args []redcon.RESP) {
	key := args[0].Bytes()
	args = args[1:]
	zs, err := fetchZSet(key, true)
	if err != nil {
		writer.WriteError(err.Error())
		return
	}
	var count int
	for i := 0; i < len(args); i += 2 {
		score := args[i].Float()
		key := args[i+1].String()
		if zs.Set(key, score) {
			count++
		}
	}
	writer.WriteInt(count)
}

func zrankCommand(writer *resp.Writer, args []redcon.RESP) {
	key := args[0].Bytes()
	member := bytesconv.B2S(args[1].Bytes())
	zs, err := fetchZSet(key)
	if err != nil {
		writer.WriteError(err.Error())
		return
	}
	rank := zs.Rank(member)
	if rank < 0 {
		writer.WriteNull()
	} else {
		writer.WriteInt(rank)
	}
}

func zremCommand(writer *resp.Writer, args []redcon.RESP) {
	key := args[0].Bytes()
	zs, err := fetchZSet(key)
	if err != nil {
		writer.WriteError(err.Error())
		return
	}
	var count int
	for _, arg := range args[1:] {
		if zs.Remove(bytesconv.B2S(arg.Bytes())) {
			count++
		}
	}
	writer.WriteInt(count)
}

func zrangeCommand(writer *resp.Writer, args []redcon.RESP) {
	key := args[0].Bytes()
	start := int(args[1].Int())
	stop := int(args[2].Int())

	zs, err := fetchZSet(key)
	if err != nil {
		writer.WriteError(err.Error())
		return
	}
	if stop == -1 {
		stop = zs.Len()
	}
	start = min(start, stop)

	withScores := len(args) == 4 && equalFold(bytesconv.B2S(args[3].Bytes()), WithScores)
	if withScores {
		writer.WriteArray((stop - start) * 2)
	} else {
		writer.WriteArray(stop - start)
	}
	zs.Scan(func(key string, score float64) {
		if start <= 0 && stop >= 0 {
			writer.WriteBulkString(key)
			if withScores {
				writer.WriteAny(score)
			}
		}
		start--
		stop--
	})
}

func zpopminCommand(writer *resp.Writer, args []redcon.RESP) {
	key := args[0].Bytes()
	count := 1
	if len(args) > 1 {
		count = int(args[1].Int())
	}
	zs, err := fetchZSet(key)
	if err != nil {
		writer.WriteError(err.Error())
		return
	}
	n := min(zs.Len(), count)
	writer.WriteArray(n * 2)
	for range n {
		kstr, score := zs.PopMin()
		writer.WriteBulkString(kstr)
		writer.WriteAny(score)
	}
}
