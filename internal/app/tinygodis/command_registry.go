//go:build linux

package tinygodis

import (
	"fmt"
	"strings"

	"github.com/tidwall/redcon"
	"github.com/yiyanren/tinygodis/internal/resp"
)

const (
	KeepTtl    = "KEEPTTL"
	Count      = "COUNT"
	NX         = "NX"
	EX         = "EX"
	PX         = "PX"
	WithScores = "WITHSCORES"
)

type Command struct {
	name       string
	handler    func(writer *resp.Writer, args []redcon.RESP)
	minArgsNum int
	persist    bool
}

var cmdTable = []*Command{
	{"set", setCommand, 2, true},
	{"get", getCommand, 1, false},
	{"del", delCommand, 1, true},
	{"type", typeCommand, 1, false},
	{"scan", scanCommand, 1, false},
	{"incr", incrCommand, 1, true},
	{"hset", hsetCommand, 3, true},
	{"hget", hgetCommand, 2, false},
	{"hdel", hdelCommand, 2, true},
	{"hgetall", hgetallCommand, 1, false},
	{"rpush", rpushCommand, 2, true},
	{"lpush", lpushCommand, 2, true},
	{"rpop", rpopCommand, 1, true},
	{"lpop", lpopCommand, 1, true},
	{"lrange", lrangeCommand, 3, false},
	{"sadd", saddCommand, 2, true},
	{"srem", sremCommand, 2, true},
	{"spop", spopCommand, 1, true},
	{"smembers", smembersCommand, 1, false},
	{"zadd", zaddCommand, 3, true},
	{"zrem", zremCommand, 2, true},
	{"zrank", zrankCommand, 2, false},
	{"zpopmin", zpopminCommand, 1, true},
	{"zrange", zrangeCommand, 3, false},
	{"ping", pingCommand, 0, false},
	{"hello", helloCommand, 0, false},
	{"flushdb", flushdbCommand, 0, true},
	{"load", loadCommand, 0, false},
	{"save", saveCommand, 0, false},
	{"config", configCommand, 2, false},
}

func equalFold(a, b string) bool {
	return len(a) == len(b) && strings.EqualFold(a, b)
}

func lookupCommand(name string) (*Command, error) {
	for _, c := range cmdTable {
		if equalFold(name, c.name) {
			return c, nil
		}
	}
	return nil, fmt.Errorf("%w '%s'", errUnknownCommand, name)
}

func (cmd *Command) process(writer *resp.Writer, args []redcon.RESP) {
	if len(args) < cmd.minArgsNum {
		writer.WriteError(errWrongArguments.Error())
		return
	}
	cmd.handler(writer, args)
}

func pingCommand(writer *resp.Writer, _ []redcon.RESP) {
	writer.WriteString("PONG")
}
