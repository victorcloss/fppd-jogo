// main.go - VERSÃO CORRIGIDA com interações automáticas funcionando
package main

import (
	"os"
	"time"
)

func main() {
	interfaceIniciar()
	defer interfaceFinalizar()

	mapaFile := "mapa.txt"
	if len(os.Args) > 1 {
		mapaFile = os.Args[1]
	}

	jogo := jogoNovo()
	if err := jogoCarregarMapa(mapaFile, &jogo); err != nil {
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
				select {
				case tesouroChan <- MsgTesouro{X: jogo.PosX, Y: jogo.PosY, Aparecer: false}:
				default:
				}
			}

			liberarAcessoMapa()
		}
	}
}
