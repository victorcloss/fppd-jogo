package server

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/victorcloss/fppd-jogo/rpc"
)

// GameServer gerencia o estado do jogo multiplayer
type GameServer struct {
	mu sync.Mutex // Mutex para proteger acesso concorrente ao estado

	// Estado do jogo
	jogadores map[string]*rpc.PlayerInfo // Mapa de jogadores (ID -> PlayerInfo)

	// Controle de exactly-once: mapa de (playerID -> map[sequenceNumber -> bool])
	// Armazena quais comandos já foram processados para cada jogador
	comandosProcessados map[string]map[int64]bool

	// Contador para gerar IDs únicos de jogadores
	proximoID int
}

// NewGameServer cria uma nova instância do servidor de jogo
func NewGameServer() *GameServer {
	log.Println("[SERVIDOR] Inicializando servidor de jogo...")
	return &GameServer{
		jogadores:           make(map[string]*rpc.PlayerInfo),
		comandosProcessados: make(map[string]map[int64]bool),
		proximoID:           1,
	}
}

// ====== MÉTODOS RPC ======

// RegisterPlayer registra um novo jogador no servidor
func (s *GameServer) RegisterPlayer(req *rpc.RegisterPlayerRequest, resp *rpc.RegisterPlayerResponse) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	log.Printf("[RPC] RegisterPlayer - Requisição recebida: Nome=%s", req.Nome)

	// Gerar ID único para o jogador
	playerID := fmt.Sprintf("player_%d", s.proximoID)
	s.proximoID++

	// Criar novo jogador com valores iniciais
	novoJogador := &rpc.PlayerInfo{
		ID:              playerID,
		Nome:            req.Nome,
		PosX:            1, // Posição inicial padrão
		PosY:            1,
		Vidas:           3,              // 3 vidas iniciais
		Pontos:          0,              // 0 pontos iniciais
		UltimaAtividade: time.Now(),
		Ativo:           true,
	}

	// Adicionar jogador ao mapa
	s.jogadores[playerID] = novoJogador

	// Inicializar mapa de comandos processados para este jogador
	s.comandosProcessados[playerID] = make(map[int64]bool)

	// Preparar resposta
	resp.PlayerID = playerID
	resp.Success = true
	resp.Message = fmt.Sprintf("Jogador %s registrado com sucesso! ID: %s", req.Nome, playerID)

	log.Printf("[RPC] RegisterPlayer - Resposta: PlayerID=%s, Success=%t", resp.PlayerID, resp.Success)
	log.Printf("[SERVIDOR] Total de jogadores ativos: %d", len(s.jogadores))

	return nil
}

// UpdatePosition atualiza a posição de um jogador (com exactly-once)
func (s *GameServer) UpdatePosition(req *rpc.UpdatePositionRequest, resp *rpc.UpdatePositionResponse) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	log.Printf("[RPC] UpdatePosition - Requisição recebida: PlayerID=%s, Pos=(%d,%d), Seq=%d",
		req.PlayerID, req.PosX, req.PosY, req.SequenceNumber)

	// Verificar se jogador existe
	jogador, existe := s.jogadores[req.PlayerID]
	if !existe {
		resp.Success = false
		resp.Message = "Jogador não encontrado"
		log.Printf("[RPC] UpdatePosition - ERRO: Jogador %s não encontrado", req.PlayerID)
		return nil
	}

	// Verificar exactly-once: se comando já foi processado, retornar sucesso sem reexecutar
	if s.comandosProcessados[req.PlayerID][req.SequenceNumber] {
		resp.Success = true
		resp.Message = "Comando já processado anteriormente (exactly-once)"
		log.Printf("[RPC] UpdatePosition - AVISO: Comando Seq=%d já processado para %s (retransmissão detectada)",
			req.SequenceNumber, req.PlayerID)
		return nil
	}

	// Atualizar posição do jogador
	jogador.PosX = req.PosX
	jogador.PosY = req.PosY
	jogador.UltimaAtividade = time.Now()

	// Marcar comando como processado
	s.comandosProcessados[req.PlayerID][req.SequenceNumber] = true

	resp.Success = true
	resp.Message = "Posição atualizada com sucesso"

	log.Printf("[RPC] UpdatePosition - Resposta: Success=%t, NovaPos=(%d,%d)",
		resp.Success, jogador.PosX, jogador.PosY)

	return nil
}

// UpdateStats atualiza as estatísticas de um jogador (com exactly-once)
func (s *GameServer) UpdateStats(req *rpc.UpdateStatsRequest, resp *rpc.UpdateStatsResponse) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	log.Printf("[RPC] UpdateStats - Requisição recebida: PlayerID=%s, Vidas=%d, Pontos=%d, Seq=%d",
		req.PlayerID, req.Vidas, req.Pontos, req.SequenceNumber)

	// Verificar se jogador existe
	jogador, existe := s.jogadores[req.PlayerID]
	if !existe {
		resp.Success = false
		resp.Message = "Jogador não encontrado"
		log.Printf("[RPC] UpdateStats - ERRO: Jogador %s não encontrado", req.PlayerID)
		return nil
	}

	// Verificar exactly-once
	if s.comandosProcessados[req.PlayerID][req.SequenceNumber] {
		resp.Success = true
		resp.Message = "Comando já processado anteriormente (exactly-once)"
		log.Printf("[RPC] UpdateStats - AVISO: Comando Seq=%d já processado para %s (retransmissão detectada)",
			req.SequenceNumber, req.PlayerID)
		return nil
	}

	// Atualizar estatísticas
	jogador.Vidas = req.Vidas
	jogador.Pontos = req.Pontos
	jogador.UltimaAtividade = time.Now()

	// Marcar comando como processado
	s.comandosProcessados[req.PlayerID][req.SequenceNumber] = true

	resp.Success = true
	resp.Message = "Estatísticas atualizadas com sucesso"

	log.Printf("[RPC] UpdateStats - Resposta: Success=%t, NovasStats=(Vidas:%d, Pontos:%d)",
		resp.Success, jogador.Vidas, jogador.Pontos)

	return nil
}

// GetGameState retorna o estado completo do jogo
func (s *GameServer) GetGameState(req *rpc.GetGameStateRequest, resp *rpc.GetGameStateResponse) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	log.Printf("[RPC] GetGameState - Requisição recebida: PlayerID=%s", req.PlayerID)

	// Criar cópia do estado do jogo para evitar modificações externas
	estadoJogo := &rpc.GameState{
		Jogadores: make(map[string]*rpc.PlayerInfo),
		Timestamp: time.Now(),
	}

	// Copiar apenas jogadores ativos
	jogadoresAtivos := 0
	for id, jogador := range s.jogadores {
		if jogador.Ativo {
			// Criar cópia do jogador
			jogadorCopia := &rpc.PlayerInfo{
				ID:              jogador.ID,
				Nome:            jogador.Nome,
				PosX:            jogador.PosX,
				PosY:            jogador.PosY,
				Vidas:           jogador.Vidas,
				Pontos:          jogador.Pontos,
				UltimaAtividade: jogador.UltimaAtividade,
				Ativo:           jogador.Ativo,
			}
			estadoJogo.Jogadores[id] = jogadorCopia
			jogadoresAtivos++
		}
	}

	resp.State = estadoJogo
	resp.Success = true
	resp.Message = fmt.Sprintf("Estado do jogo com %d jogadores ativos", jogadoresAtivos)

	log.Printf("[RPC] GetGameState - Resposta: Success=%t, JogadoresAtivos=%d",
		resp.Success, jogadoresAtivos)

	return nil
}

// DisconnectPlayer desconecta um jogador do servidor (com exactly-once)
func (s *GameServer) DisconnectPlayer(req *rpc.DisconnectPlayerRequest, resp *rpc.DisconnectPlayerResponse) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	log.Printf("[RPC] DisconnectPlayer - Requisição recebida: PlayerID=%s, Seq=%d",
		req.PlayerID, req.SequenceNumber)

	// Verificar se jogador existe
	jogador, existe := s.jogadores[req.PlayerID]
	if !existe {
		resp.Success = false
		resp.Message = "Jogador não encontrado"
		log.Printf("[RPC] DisconnectPlayer - ERRO: Jogador %s não encontrado", req.PlayerID)
		return nil
	}

	// Verificar exactly-once
	if s.comandosProcessados[req.PlayerID][req.SequenceNumber] {
		resp.Success = true
		resp.Message = "Comando já processado anteriormente (exactly-once)"
		log.Printf("[RPC] DisconnectPlayer - AVISO: Comando Seq=%d já processado para %s (retransmissão detectada)",
			req.SequenceNumber, req.PlayerID)
		return nil
	}

	// Marcar jogador como inativo (não remove do mapa para manter histórico)
	jogador.Ativo = false
	jogador.UltimaAtividade = time.Now()

	// Marcar comando como processado
	s.comandosProcessados[req.PlayerID][req.SequenceNumber] = true

	resp.Success = true
	resp.Message = fmt.Sprintf("Jogador %s desconectado com sucesso", jogador.Nome)

	log.Printf("[RPC] DisconnectPlayer - Resposta: Success=%t, Jogador=%s desconectado",
		resp.Success, jogador.Nome)
	log.Printf("[SERVIDOR] Total de jogadores ativos: %d", s.contarJogadoresAtivos())

	return nil
}

// Heartbeat mantém o jogador ativo e atualiza timestamp
func (s *GameServer) Heartbeat(req *rpc.HeartbeatRequest, resp *rpc.HeartbeatResponse) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Não logar heartbeats para reduzir verbosidade
	// log.Printf("[RPC] Heartbeat - PlayerID=%s", req.PlayerID)

	jogador, existe := s.jogadores[req.PlayerID]
	if !existe {
		resp.Success = false
		resp.Message = "Jogador não encontrado"
		return nil
	}

	jogador.UltimaAtividade = time.Now()
	resp.Success = true
	resp.Message = "Heartbeat recebido"

	return nil
}

// ====== MÉTODOS AUXILIARES ======

// contarJogadoresAtivos retorna o número de jogadores ativos (deve ser chamado com lock)
func (s *GameServer) contarJogadoresAtivos() int {
	count := 0
	for _, jogador := range s.jogadores {
		if jogador.Ativo {
			count++
		}
	}
	return count
}

// LimparJogadoresInativos remove jogadores inativos há mais de X minutos
func (s *GameServer) LimparJogadoresInativos(timeout time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()

	agora := time.Now()
	removidos := 0

	for id, jogador := range s.jogadores {
		if !jogador.Ativo && agora.Sub(jogador.UltimaAtividade) > timeout {
			delete(s.jogadores, id)
			delete(s.comandosProcessados, id)
			removidos++
		}
	}

	if removidos > 0 {
		log.Printf("[SERVIDOR] Limpeza: %d jogadores inativos removidos", removidos)
	}
}

// IniciarLimpezaPeriodica inicia goroutine para limpar jogadores inativos periodicamente
func (s *GameServer) IniciarLimpezaPeriodica(intervalo, timeout time.Duration) {
	go func() {
		ticker := time.NewTicker(intervalo)
		defer ticker.Stop()

		for range ticker.C {
			s.LimparJogadoresInativos(timeout)
		}
	}()
}
