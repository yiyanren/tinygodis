//go:build linux

package tinygodis

func RegisterAeLoop(server *Server) {
	server.aeLoop.AddRead(server.fd, AcceptHandler, nil)
	server.aeLoop.AddTimeEvent(AeNormal, 100, CronEvictExpired, nil)
	if configGetAppendOnly() {
		server.aeLoop.AddTimeEvent(AeNormal, 1000, CronSyncAOF, nil)
	}
}

func Run() {
	RegisterAeLoop(&server)
	log.Info().Msg("tinygodis server is ready to accept.")
	server.aeLoop.AeMain()
}
