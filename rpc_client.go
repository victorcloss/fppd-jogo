package main

import (
	"fmt"
	"log"
	"net/rpc"
	"sync"
	"time"

	rpcTypes "github.com/victorcloss/fppd-jogo/rpc"
)

// RPCClient gerencia a comunicação com o servidor RPC
type RPCClient struct {
	mu             sync.Mutex        // Mutex para proteger acesso concorrente
	client         *rpc.Client       // Cliente RPC
	playerID       string            // ID do jogador neste cliente
	playerName     string            // Nome do jogador
	sequenceNumber int64             // Número de sequência para exactly-once
	serverAddr     string            // Endereço do servidor
	connected      bool              // Se está conectado
	outrosJogadores map[string]*rpcTypes.PlayerInfo // Outros jogadores no jogo
}

// NewRPCClient cria uma nova instância do cliente RPC
func NewRPCClient(serverAddr, playerName string) *RPCClient {
	return &RPCClient{
		serverAddr:      serverAddr,
		playerName:      playerName,
		sequenceNumber:  0,
		connected:       false,
		outrosJogadores: make(map[string]*rpcTypes.PlayerInfo),
	}
}

// Connect conecta ao servidor RPC e registra o jogador
func (c *RPCClient) Connect() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	log.Printf("[CLIENTE] Conectando ao servidor %s...", c.serverAddr)

	// Tentar conectar com retry
	var client *rpc.Client
	var err error

	maxTentativas := 5
	for tentativa := 1; tentativa <= maxTentativas; tentativa++ {
		client, err = rpc.Dial("tcp", c.serverAddr)
		if err == nil {
			break
		}

		log.Printf("[CLIENTE] Tentativa %d/%d falhou: %v", tentativa, maxTentativas, err)
		if tentativa < maxTentativas {
			time.Sleep(time.Duration(tentativa) * time.Second)
		}
	}

	if err != nil {
		return fmt.Errorf("falha ao conectar após %d tentativas: %v", maxTentativas, err)
	}

	c.client = client
	c.connected = true

	log.Println("[CLIENTE] Conectado ao servidor com sucesso!")

	// Registrar jogador
	req := &rpcTypes.RegisterPlayerRequest{
		Nome: c.playerName,
	}
	resp := &rpcTypes.RegisterPlayerResponse{}

	err = c.callWithRetry("GameServer.RegisterPlayer", req, resp)
	if err != nil {
		c.connected = false
		c.client.Close()
		return fmt.Errorf("falha ao registrar jogador: %v", err)
	}

	if !resp.Success {
		c.connected = false
		c.client.Close()
		return fmt.Errorf("registro falhou: %s", resp.Message)
	}

	c.playerID = resp.PlayerID
	log.Printf("[CLIENTE] Registrado com sucesso! PlayerID: %s", c.playerID)

	return nil
}

// Disconnect desconecta do servidor
func (c *RPCClient) Disconnect() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.connected {
		return nil
	}

	log.Println("[CLIENTE] Desconectando do servidor...")

	// Enviar comando de desconexão
	c.sequenceNumber++
	req := &rpcTypes.DisconnectPlayerRequest{
		PlayerID:       c.playerID,
		SequenceNumber: c.sequenceNumber,
	}
	resp := &rpcTypes.DisconnectPlayerResponse{}

	// Não usar retry aqui pois estamos desconectando
	err := c.client.Call("GameServer.DisconnectPlayer", req, resp)
	if err != nil {
		log.Printf("[CLIENTE] Erro ao desconectar: %v", err)
	}

	c.client.Close()
	c.connected = false

	log.Println("[CLIENTE] Desconectado do servidor")

	return nil
}

// UpdatePosition envia atualização de posição ao servidor
func (c *RPCClient) UpdatePosition(x, y int) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.connected {
		return fmt.Errorf("não conectado ao servidor")
	}

	// Incrementar número de sequência
	c.sequenceNumber++

	req := &rpcTypes.UpdatePositionRequest{
		PlayerID:       c.playerID,
		PosX:           x,
		PosY:           y,
		SequenceNumber: c.sequenceNumber,
	}
	resp := &rpcTypes.UpdatePositionResponse{}

	err := c.callWithRetry("GameServer.UpdatePosition", req, resp)
	if err != nil {
		return fmt.Errorf("falha ao atualizar posição: %v", err)
	}

	if !resp.Success {
		return fmt.Errorf("atualização de posição falhou: %s", resp.Message)
	}

	return nil
}

// UpdateStats envia atualização de estatísticas ao servidor
func (c *RPCClient) UpdateStats(vidas, pontos int) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.connected {
		return fmt.Errorf("não conectado ao servidor")
	}

	// Incrementar número de sequência
	c.sequenceNumber++

	req := &rpcTypes.UpdateStatsRequest{
		PlayerID:       c.playerID,
		Vidas:          vidas,
		Pontos:         pontos,
		SequenceNumber: c.sequenceNumber,
	}
	resp := &rpcTypes.UpdateStatsResponse{}

	err := c.callWithRetry("GameServer.UpdateStats", req, resp)
	if err != nil {
		return fmt.Errorf("falha ao atualizar estatísticas: %v", err)
	}

	if !resp.Success {
		return fmt.Errorf("atualização de estatísticas falhou: %s", resp.Message)
	}

	return nil
}

// GetGameState obtém o estado atual do jogo do servidor
func (c *RPCClient) GetGameState() (*rpcTypes.GameState, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.connected {
		return nil, fmt.Errorf("não conectado ao servidor")
	}

	req := &rpcTypes.GetGameStateRequest{
		PlayerID: c.playerID,
	}
	resp := &rpcTypes.GetGameStateResponse{}

	err := c.callWithRetry("GameServer.GetGameState", req, resp)
	if err != nil {
		return nil, fmt.Errorf("falha ao obter estado do jogo: %v", err)
	}

	if !resp.Success {
		return nil, fmt.Errorf("obtenção de estado falhou: %s", resp.Message)
	}

	// Atualizar cache local de outros jogadores (excluindo este jogador)
	c.outrosJogadores = make(map[string]*rpcTypes.PlayerInfo)
	for id, jogador := range resp.State.Jogadores {
		if id != c.playerID {
			c.outrosJogadores[id] = jogador
		}
	}

	return resp.State, nil
}

// Heartbeat envia heartbeat ao servidor para manter conexão ativa
func (c *RPCClient) Heartbeat() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.connected {
		return fmt.Errorf("não conectado ao servidor")
	}

	req := &rpcTypes.HeartbeatRequest{
		PlayerID: c.playerID,
	}
	resp := &rpcTypes.HeartbeatResponse{}

	// Heartbeat não precisa de retry agressivo
	err := c.client.Call("GameServer.Heartbeat", req, resp)
	if err != nil {
		return err
	}

	return nil
}

// GetOutrosJogadores retorna cópia dos outros jogadores (thread-safe)
func (c *RPCClient) GetOutrosJogadores() map[string]*rpcTypes.PlayerInfo {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Criar cópia para evitar condições de corrida
	copia := make(map[string]*rpcTypes.PlayerInfo)
	for id, jogador := range c.outrosJogadores {
		copia[id] = &rpcTypes.PlayerInfo{
			ID:     jogador.ID,
			Nome:   jogador.Nome,
			PosX:   jogador.PosX,
			PosY:   jogador.PosY,
			Vidas:  jogador.Vidas,
			Pontos: jogador.Pontos,
			Ativo:  jogador.Ativo,
		}
	}
	return copia
}

// GetPlayerID retorna o ID do jogador
func (c *RPCClient) GetPlayerID() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.playerID
}

// IsConnected retorna se está conectado
func (c *RPCClient) IsConnected() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.connected
}

// callWithRetry executa chamada RPC com retry automático em caso de falha
func (c *RPCClient) callWithRetry(method string, req interface{}, resp interface{}) error {
	maxTentativas := 3
	var err error

	for tentativa := 1; tentativa <= maxTentativas; tentativa++ {
		err = c.client.Call(method, req, resp)
		if err == nil {
			return nil
		}

		log.Printf("[CLIENTE] Chamada %s falhou (tentativa %d/%d): %v",
			method, tentativa, maxTentativas, err)

		if tentativa < maxTentativas {
			// Backoff exponencial: 100ms, 200ms, 400ms...
			backoff := time.Duration(100*(1<<(tentativa-1))) * time.Millisecond
			time.Sleep(backoff)
		}
	}

	return fmt.Errorf("chamada %s falhou após %d tentativas: %v", method, maxTentativas, err)
}

// IniciarAtualizacaoEstado inicia goroutine que busca estado do jogo periodicamente
func (c *RPCClient) IniciarAtualizacaoEstado(intervalo time.Duration) {
	go func() {
		ticker := time.NewTicker(intervalo)
		defer ticker.Stop()

		for range ticker.C {
			if !c.IsConnected() {
				continue
			}

			_, err := c.GetGameState()
			if err != nil {
				log.Printf("[CLIENTE] Erro ao atualizar estado do jogo: %v", err)
			}
		}
	}()
}

// IniciarHeartbeat inicia goroutine que envia heartbeats periodicamente
func (c *RPCClient) IniciarHeartbeat(intervalo time.Duration) {
	go func() {
		ticker := time.NewTicker(intervalo)
		defer ticker.Stop()

		for range ticker.C {
			if !c.IsConnected() {
				continue
			}

			err := c.Heartbeat()
			if err != nil {
				log.Printf("[CLIENTE] Erro ao enviar heartbeat: %v", err)
			}
		}
	}()
}
