//go:build linux

package tinygodis

import (
	"fmt"
	"strings"

	"github.com/tidwall/redcon"
	"github.com/yiyanren/tinygodis/internal/resp"
)

func flushdbCommand(writer *resp.Writer, _ []redcon.RESP) {
	db.dict = NewDict()
	writer.WriteString("OK")
}

func helloCommand(writer *resp.Writer, _ []redcon.RESP) {
	writer.WriteAny(map[string]any{
		"server":  "tinygodis",
		"version": "1.0.0",
		"proto":   2,
		"mode":    "standalone",
		"role":    "master",
	})
}

func loadCommand(writer *resp.Writer, _ []redcon.RESP) {
	db.dict = NewDict()
	if err := db.rdb.LoadDB(); err != nil {
		writer.WriteError(err.Error())
		return
	}
	writer.WriteString("OK")
}

func saveCommand(writer *resp.Writer, _ []redcon.RESP) {
	if err := db.rdb.SaveDB(); err != nil {
		writer.WriteError(err.Error())
		return
	}
	writer.WriteString("OK")
}

func configCommand(writer *resp.Writer, args []redcon.RESP) {
	key := args[0].String()
	op := args[1].String()
	switch strings.ToLower(op) {
	case "get":
		writer.WriteAny(configGet(key))
	case "set":
		writer.WriteString("OK")
	default:
		writer.WriteError(fmt.Sprintf("ERR unknown op type: %s", op))
	}
}
