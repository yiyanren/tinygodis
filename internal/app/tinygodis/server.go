//go:build linux

package tinygodis

import (
	"github.com/dustin/go-humanize"
	"github.com/tidwall/redcon"
	"github.com/yiyanren/tinygodis/internal/bytesconv"
	"github.com/yiyanren/tinygodis/internal/iface"
	"github.com/yiyanren/tinygodis/internal/list"
	"github.com/yiyanren/tinygodis/internal/resp"
	"github.com/yiyanren/tinygodis/internal/socket"
)

const (
	QueryBufSize    = 8 * KB
	MaxQueryDataLen = 128 * MB
)

type (
	Map  = iface.MapI
	Set  = iface.SetI
	List = *list.QuickList
	ZSet = iface.ZSetI
)

type DB struct {
	dict *Dict
	aof  *Aof
	rdb  *Rdb
}

type Client struct {
	fd          int
	recvx       int
	readx       int
	queryBuf    []byte
	replyWriter *resp.Writer

	argsBuf [][]byte
	respBuf []redcon.RESP
}

type Server struct {
	fd      int
	aeLoop  *AeLoop
	clients map[int]*Client
}

var (
	db     DB
	server Server
)

func Bootstrap(configPath string) error {
	if err := InitConfig(configPath); err != nil {
		return err
	}
	if err := initServer(); err != nil {
		return err
	}
	if err := InitDB(); err != nil {
		return err
	}
	return nil
}

func ServerInstance() *Server {
	return &server
}

func InitDB() (err error) {
	db.dict = NewDict()

	if configGetBool("save") {
		db.rdb = NewRdb()
		log.Debug().Msg("start loading rdb file...")
		if err = db.rdb.LoadDB(); err != nil {
			return err
		}
	}
	if configGetAppendOnly() {
		db.aof, err = NewAof(configGetAppendFileName())
		if err != nil {
			return
		}
		log.Debug().Msg("start loading aof file...")

		emptyWriter := resp.NewWriter()
		return db.aof.Read(func(args []redcon.RESP) {
			command := bytesconv.B2S(args[0].Bytes())
			cmd, err := lookupCommand(command)
			if err == nil {
				cmd.process(emptyWriter, args[1:])
				emptyWriter.Reset()
			}
		})
	}
	return nil
}

func AcceptHandler(loop *AeLoop, fd int, _ interface{}) {
	cfd, err := socket.Accept(fd)
	if err != nil {
		log.Error().Msgf("accept err: %v", err)
		return
	}
	log.Info().Msgf("accept new client fd: %d", cfd)

	client := &Client{
		fd:          cfd,
		replyWriter: resp.NewWriter(),
		queryBuf:    make([]byte, QueryBufSize),
		argsBuf:     make([][]byte, 8),
		respBuf:     make([]redcon.RESP, 8),
	}
	server.clients[cfd] = client
	loop.AddRead(cfd, ReadQueryFromClient, client)
}

func ReadQueryFromClient(_ *AeLoop, fd int, extra interface{}) {
	client := extra.(*Client)
	readSize := 0

READ:
	n, err := socket.Read(fd, client.queryBuf[client.recvx:])
	if err != nil {
		log.Error().Msgf("client %v read err: %v", fd, err)
		freeClient(client)
		return
	}
	readSize += n
	client.recvx += n

	if readSize == 0 {
		freeClient(client)
		return
	}

	if client.recvx >= MaxQueryDataLen {
		log.Error().Msgf("client %d read query data too large, now free", fd)
		freeClient(client)
		return
	}

	if client.recvx == len(client.queryBuf) {
		client.queryBuf = append(client.queryBuf, make([]byte, client.recvx)...)
		sz := uint64(len(client.queryBuf))
		log.Warn().Msgf("client %d queryBuf grow up to size %s", fd, humanize.Bytes(sz))
		goto READ
	}

	ProcessQueryBuf(client)
}

func resetClient(client *Client) {
	client.readx = 0
	client.recvx = 0
}

func freeClient(client *Client) {
	delete(server.clients, client.fd)
	server.aeLoop.ModDetach(client.fd)
	_ = socket.Close(client.fd)
	log.Info().Msgf("free client %d", client.fd)
}

func ProcessQueryBuf(client *Client) {
	for client.readx < client.recvx {
		queryBuf := client.queryBuf[client.readx:client.recvx]
		respBuf := client.respBuf[:0]
		argsBuf := client.argsBuf[:0]

		complete, args, _, left, err := redcon.ReadNextCommand(queryBuf, argsBuf)
		if err != nil {
			log.Error().Msgf("read next command error: %v", err)
			resetClient(client)
			return
		}
		if !complete {
			break
		}
		n := len(queryBuf) - len(left)
		client.readx += n

		command := bytesconv.B2S(args[0])
		for _, arg := range args[1:] {
			respBuf = append(respBuf, redcon.RESP{Data: arg})
		}

		cmd, err := lookupCommand(command)
		if err != nil {
			client.replyWriter.WriteError(err.Error())
			log.Error().Msg(err.Error())

		} else {
			cmd.process(client.replyWriter, respBuf)
			if cmd.persist && configGetAppendOnly() {
				_, _ = db.aof.Write(queryBuf[:n])
			}
		}
	}
	if client.readx == client.recvx {
		resetClient(client)
	}
	server.aeLoop.ModWrite(client.fd, SendReplyToClient, client)
}

func SendReplyToClient(loop *AeLoop, fd int, extra interface{}) {
	client := extra.(*Client)
	sentbuf := client.replyWriter.Buffer()

	n, err := socket.Write(fd, sentbuf)
	if err != nil {
		log.Error().Msgf("send reply err: %v", err)
		freeClient(client)
		return
	}
	if n != len(sentbuf) {
		log.Error().Msgf("send packet size error: %d %d", n, len(sentbuf))
	}

	client.replyWriter.Reset()
	loop.ModRead(fd, ReadQueryFromClient, client)
}

func initServer() (err error) {
	server.clients = make(map[int]*Client)
	server.aeLoop, err = AeLoopCreate()
	if err != nil {
		return err
	}
	server.fd, err = socket.TcpServer(configGetPort())
	if err != nil {
		return err
	}
	return nil
}

func CronSyncAOF(_ *AeLoop, _ int, _ interface{}) {
	if err := db.aof.Flush(); err != nil {
		log.Error().Msgf("sync aof error: %v", err)
	}
}

func CronEvictExpired(_ *AeLoop, _ int, _ interface{}) {
	db.dict.EvictExpired()
}
