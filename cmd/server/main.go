package main

import (
	"flag"
	"log"
	"net"
	"net/rpc"
	"time"

	"github.com/victorcloss/fppd-jogo/server"
)

func main() {
	// Parâmetros de linha de comando
	porta := flag.String("porta", "8080", "Porta para o servidor RPC")
	flag.Parse()

	// Criar servidor de jogo
	gameServer := server.NewGameServer()

	// Registrar servidor RPC
	err := rpc.Register(gameServer)
	if err != nil {
		log.Fatalf("[ERRO] Falha ao registrar servidor RPC: %v", err)
	}

	log.Println("[SERVIDOR] Servidor RPC registrado com sucesso")

	// Iniciar limpeza periódica de jogadores inativos
	// A cada 5 minutos, remove jogadores inativos há mais de 10 minutos
	gameServer.IniciarLimpezaPeriodica(5*time.Minute, 10*time.Minute)
	log.Println("[SERVIDOR] Limpeza periódica de jogadores inativos iniciada")

	// Criar listener TCP
	endereco := ":" + *porta
	listener, err := net.Listen("tcp", endereco)
	if err != nil {
		log.Fatalf("[ERRO] Falha ao criar listener na porta %s: %v", *porta, err)
	}
	defer listener.Close()

	log.Printf("[SERVIDOR] Servidor de jogo multiplayer iniciado na porta %s", *porta)
	log.Println("[SERVIDOR] Aguardando conexões de clientes...")
	log.Println("=" + string(make([]byte, 70)) + "=")

	// Loop principal: aceitar conexões
	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("[ERRO] Erro ao aceitar conexão: %v", err)
			continue
		}

		log.Printf("[SERVIDOR] Nova conexão recebida de: %s", conn.RemoteAddr())

		// Processar conexão em goroutine separada
		go rpc.ServeConn(conn)
	}
}
