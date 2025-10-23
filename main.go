// main.go - VERSÃO CORRIGIDA com interações automáticas funcionando
package main

import (
	"flag"
	"log"
	"os"
	"time"
)

// Variável global para o cliente RPC (necessária para acesso em múltiplas funções)
var rpcClient *RPCClient

func main() {
	// Parâmetros de linha de comando
	serverAddr := flag.String("server", "localhost:8080", "Endereço do servidor RPC (host:porta)")
	playerName := flag.String("nome", "Jogador", "Nome do jogador")
	mapaFile := flag.String("mapa", "mapa.txt", "Arquivo do mapa")
	flag.Parse()

	// Configurar logging para arquivo
	logFile, err := os.OpenFile("cliente.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
	if err == nil {
		log.SetOutput(logFile)
		defer logFile.Close()
	}

	// Conectar ao servidor RPC
	log.Printf("Iniciando cliente multiplayer - Nome: %s, Servidor: %s", *playerName, *serverAddr)
	rpcClient = NewRPCClient(*serverAddr, *playerName)

	err = rpcClient.Connect()
	if err != nil {
		log.Fatalf("ERRO: Falha ao conectar ao servidor: %v\n", err)
	}
	defer rpcClient.Disconnect()

	log.Printf("Conectado ao servidor! PlayerID: %s", rpcClient.GetPlayerID())

	// Iniciar goroutines de comunicação com servidor
	// Atualização do estado do jogo a cada 500ms
	rpcClient.IniciarAtualizacaoEstado(500 * time.Millisecond)
	// Heartbeat a cada 2 segundos
	rpcClient.IniciarHeartbeat(2 * time.Second)

	interfaceIniciar()
	defer interfaceFinalizar()

	jogo := jogoNovo()
	if err := jogoCarregarMapa(*mapaFile, &jogo); err != nil {
		panic(err)
	}

	// Inicializa o sistema de exclusão mútua
	iniciarMutexMapa()

	// Criação dos canais para comunicação entre elementos
	portalChan := make(chan MsgPortal, 5)
	armadilhaChan := make(chan MsgArmadilha, 10)
	fantasmaChan := make(chan MsgFantasma, 5)
	tesouroChan := make(chan MsgTesouro, 5)
	guardianChan := make(chan MsgGuardian, 5)
	done := make(chan bool)

	// Inicia todos os elementos concorrentes
	iniciarInimigoPatrulha(&jogo, 10, 5, done)
	iniciarPortal(&jogo, portalChan, done)
	iniciarArmadilha(&jogo, armadilhaChan, done)
	iniciarFantasma(&jogo, fantasmaChan, done)
	iniciarTesouro(&jogo, tesouroChan, done)
	iniciarGuardian(&jogo, guardianChan, done)

	// Inicia o sistema de controle central que coordena os elementos
	iniciarControleCentral(&jogo, fantasmaChan, guardianChan, tesouroChan, armadilhaChan, done)

	// CORREÇÃO: Sistema de interações automáticas melhorado
	go gerenciarInteracoesCorrigido(&jogo, portalChan, tesouroChan, done)

	// Goroutine para sincronizar posição com servidor periodicamente
	go sincronizarPosicaoComServidor(&jogo, done)

	// Primeira renderização
	interfaceDesenharJogo(&jogo)

	// Loop principal do jogo
	for {
		evento := interfaceLerEventoTeclado()
		if continuar := personagemExecutarAcao(evento, &jogo, portalChan, tesouroChan); !continuar {
			// Sinaliza para todas as goroutines pararem
			close(done)
			// Aguarda um pouco para as goroutines terminarem graciosamente
			time.Sleep(100 * time.Millisecond)
			break
		}
		interfaceDesenharJogo(&jogo)
	}
}

// CORREÇÃO: Função melhorada para gerenciar interações automáticas
func gerenciarInteracoesCorrigido(jogo *Jogo, portalChan chan MsgPortal, tesouroChan chan MsgTesouro, done chan bool) {
	ticker := time.NewTicker(500 * time.Millisecond) // Mais frequente para melhor responsividade
	defer ticker.Stop()

	for {
		select {
		case <-done:
			return
		case <-ticker.C:
			obterAcessoMapa()

			// CORREÇÃO: Verifica o elemento que estava na posição antes do jogador chegar
			elementoAtual := jogo.UltimoVisitado

			// Auto-ativação do portal
			if elementoAtual.simbolo == Portal.simbolo {
				jogo.StatusMsg = "Portal detectado! Teletransporte iniciando..."
				select {
				case portalChan <- MsgPortal{X: jogo.PosX, Y: jogo.PosY, Cmd: "usar"}:
				default:
				}
			}

			// Auto-coleta de tesouro
			if elementoAtual.simbolo == Tesouro.simbolo {
				jogo.StatusMsg = "Tesouro encontrado! Coletando automaticamente..."
				jogo.Pontos += 10 // Incrementa pontos ao coletar tesouro
				select {
				case tesouroChan <- MsgTesouro{X: jogo.PosX, Y: jogo.PosY, Aparecer: false}:
				default:
				}
			}

			liberarAcessoMapa()
		}
	}
}

// sincronizarPosicaoComServidor envia atualizações de posição e stats ao servidor periodicamente
func sincronizarPosicaoComServidor(jogo *Jogo, done chan bool) {
	ticker := time.NewTicker(200 * time.Millisecond) // Atualiza posição 5x por segundo
	defer ticker.Stop()

	ultimaPosX := -1
	ultimaPosY := -1
	ultimasVidas := -1
	ultimosPontos := -1

	for {
		select {
		case <-done:
			return
		case <-ticker.C:
			if !rpcClient.IsConnected() {
				continue
			}

			obterAcessoMapa()
			posX := jogo.PosX
			posY := jogo.PosY
			vidas := jogo.Vidas
			pontos := jogo.Pontos
			liberarAcessoMapa()

			// Enviar atualização de posição apenas se mudou
			if posX != ultimaPosX || posY != ultimaPosY {
				err := rpcClient.UpdatePosition(posX, posY)
				if err != nil {
					log.Printf("Erro ao atualizar posição: %v", err)
				} else {
					ultimaPosX = posX
					ultimaPosY = posY
				}
			}

			// Enviar atualização de stats apenas se mudou
			if vidas != ultimasVidas || pontos != ultimosPontos {
				err := rpcClient.UpdateStats(vidas, pontos)
				if err != nil {
					log.Printf("Erro ao atualizar estatísticas: %v", err)
				} else {
					ultimasVidas = vidas
					ultimosPontos = pontos
				}
			}
		}
	}
}
