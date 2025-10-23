// personagem.go - VERSÃO CORRIGIDA com interações funcionando
package main

import "fmt"

// Atualiza a posição do personagem com base na tecla pressionada (WASD)
func personagemMover(tecla rune, jogo *Jogo) {
	dx, dy := 0, 0
	switch tecla {
	case 'w':
		dy = -1 // Move para cima
	case 'a':
		dx = -1 // Move para a esquerda
	case 's':
		dy = 1 // Move para baixo
	case 'd':
		dx = 1 // Move para a direita
	}

	nx, ny := jogo.PosX+dx, jogo.PosY+dy

	// Usa exclusão mútua para proteger o acesso ao mapa
	obterAcessoMapa()
	defer liberarAcessoMapa()

	// Verifica se o movimento é permitido e realiza a movimentação
	if jogoPodeMoverPara(jogo, nx, ny) {
		// CORREÇÃO: Salva o elemento de destino ANTES de mover
		elementoDestino := jogo.Mapa[ny][nx]

		// Move o personagem
		jogoMoverElemento(jogo, jogo.PosX, jogo.PosY, dx, dy)
		jogo.PosX, jogo.PosY = nx, ny

		// CORREÇÃO: Processa interações APÓS mover baseado no elemento que estava lá
		switch elementoDestino.simbolo {
		case Portal.simbolo:
			jogo.StatusMsg = "Você entrou no portal! Aguarde o teletransporte..."
			// Portal se ativa automaticamente - será processado pelo sistema
		case Armadilha.simbolo:
			jogo.StatusMsg = "Você pisou numa armadilha! Cuidado!"
		case Fantasma.simbolo:
			jogo.StatusMsg = "Você passou através do fantasma... arrepiante!"
		case Tesouro.simbolo:
			jogo.StatusMsg = "Você encontrou um tesouro! Pressione E para coletar."
		}
	} else {
		// Verifica o que está bloqueando o movimento
		if nx >= 0 && nx < len(jogo.Mapa[0]) && ny >= 0 && ny < len(jogo.Mapa) {
			elementoBloqueador := jogo.Mapa[ny][nx]
			switch elementoBloqueador.simbolo {
			case Parede.simbolo:
				jogo.StatusMsg = "Você bateu na parede!"
			case Inimigo.simbolo:
				jogo.StatusMsg = "Um inimigo está bloqueando o caminho!"
			case Guardian.simbolo:
				jogo.StatusMsg = "O guardião não deixa você passar!"
			case Armadilha.simbolo:
				jogo.StatusMsg = "Uma armadilha bloqueia o caminho!"
			default:
				jogo.StatusMsg = "Caminho bloqueado!"
			}
		}
	}
}

// CORREÇÃO: Nova função para detectar elemento na posição do jogador
func obterElementoNaPosicaoJogador(jogo *Jogo) Elemento {
	// Verifica o que estava na posição antes do jogador chegar
	return jogo.UltimoVisitado
}

// Define o que ocorre quando o jogador pressiona a tecla de interação
func personagemInteragir(jogo *Jogo, portalChan chan MsgPortal, tesouroChan chan MsgTesouro) {
	// CORREÇÃO: Verifica elemento que estava na posição antes do jogador
	elementoAtual := obterElementoNaPosicaoJogador(jogo)

	// Verifica interações baseadas no elemento atual
	switch elementoAtual.simbolo {
	case Portal.simbolo:
		jogo.StatusMsg = "Usando portal..."
		select {
		case portalChan <- MsgPortal{X: jogo.PosX, Y: jogo.PosY, Cmd: "usar"}:
			jogo.StatusMsg = "Portal ativado! Preparando teletransporte..."
		default:
			jogo.StatusMsg = "Portal não responde..."
		}
	case Tesouro.simbolo:
		jogo.StatusMsg = "Coletando tesouro!"
		select {
		case tesouroChan <- MsgTesouro{X: jogo.PosX, Y: jogo.PosY, Aparecer: false}:
			jogo.StatusMsg = "Tesouro coletado com sucesso!"
		default:
			jogo.StatusMsg = "Não foi possível coletar o tesouro"
		}
	default:
		// CORREÇÃO: Verifica elementos adjacentes para interação
		interagiu := false

		// Verifica as 4 direções adjacentes
		direccoes := [][]int{{0, -1}, {0, 1}, {-1, 0}, {1, 0}}
		for _, dir := range direccoes {
			x, y := jogo.PosX+dir[0], jogo.PosY+dir[1]
			if x >= 0 && x < len(jogo.Mapa[0]) && y >= 0 && y < len(jogo.Mapa) {
				elemento := jogo.Mapa[y][x]

				switch elemento.simbolo {
				case Portal.simbolo:
					if !interagiu {
						jogo.StatusMsg = "Portal próximo! Mova-se para ele para usar."
						interagiu = true
					}
				case Tesouro.simbolo:
					if !interagiu {
						jogo.StatusMsg = "Tesouro próximo! Mova-se para ele e pressione E."
						interagiu = true
					}
				case Vegetacao.simbolo:
					if !interagiu {
						jogo.StatusMsg = "Você examina a vegetação... nada interessante"
						interagiu = true
					}
				case Parede.simbolo:
					if !interagiu {
						jogo.StatusMsg = "Você toca na parede... é sólida"
						interagiu = true
					}
				case Inimigo.simbolo:
					if !interagiu {
						jogo.StatusMsg = "O inimigo te olha ameaçadoramente!"
						interagiu = true
					}
				case Guardian.simbolo:
					if !interagiu {
						jogo.StatusMsg = "O guardião permanece imóvel... por enquanto"
						interagiu = true
					}
				}
			}
		}

		if !interagiu {
			// CORREÇÃO: Mensagem mais informativa
			if elementoAtual.simbolo == ' ' {
				jogo.StatusMsg = "Nada para interagir aqui. Procure elementos como O (portal) ou $ (tesouro)."
			} else {
				jogo.StatusMsg = fmt.Sprintf("Interagindo com %c em (%d, %d) - nada acontece", elementoAtual.simbolo, jogo.PosX, jogo.PosY)
			}
		}
	}
}

// Processa o evento do teclado e executa a ação correspondente
func personagemExecutarAcao(ev EventoTeclado, jogo *Jogo, portalChan chan MsgPortal, tesouroChan chan MsgTesouro) bool {
	switch ev.Tipo {
	case "sair":
		jogo.StatusMsg = "Saindo do jogo..."
		return false
	case "interagir":
		personagemInteragir(jogo, portalChan, tesouroChan)
	case "mover":
		personagemMover(ev.Tecla, jogo)
	}
	return true // Continua o jogo
}
