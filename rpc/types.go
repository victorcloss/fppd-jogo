package rpc

import "time"

// PlayerInfo representa as informações de um jogador no servidor
type PlayerInfo struct {
	ID             string    // ID único do jogador
	Nome           string    // Nome do jogador
	PosX           int       // Posição X no mapa
	PosY           int       // Posição Y no mapa
	Vidas          int       // Número de vidas
	Pontos         int       // Pontuação
	UltimaAtividade time.Time // Timestamp da última atividade
	Ativo          bool      // Se o jogador está ativo na sessão
}

// GameState representa o estado completo do jogo (compartilhado entre jogadores)
type GameState struct {
	Jogadores map[string]*PlayerInfo // Mapa de jogadores (ID -> PlayerInfo)
	Timestamp time.Time              // Timestamp da última atualização
}

// ====== REQUEST/RESPONSE TYPES ======

// RegisterPlayerRequest - Requisição para registrar um novo jogador
type RegisterPlayerRequest struct {
	Nome string // Nome do jogador
}

// RegisterPlayerResponse - Resposta com ID do jogador registrado
type RegisterPlayerResponse struct {
	PlayerID string // ID único gerado para o jogador
	Success  bool   // Se o registro foi bem-sucedido
	Message  string // Mensagem de erro/sucesso
}

// UpdatePositionRequest - Requisição para atualizar posição do jogador
type UpdatePositionRequest struct {
	PlayerID       string // ID do jogador
	PosX           int    // Nova posição X
	PosY           int    // Nova posição Y
	SequenceNumber int64  // Número de sequência para exactly-once
}

// UpdatePositionResponse - Resposta da atualização de posição
type UpdatePositionResponse struct {
	Success bool   // Se a atualização foi bem-sucedida
	Message string // Mensagem de erro/sucesso
}

// UpdateStatsRequest - Requisição para atualizar estatísticas do jogador
type UpdateStatsRequest struct {
	PlayerID       string // ID do jogador
	Vidas          int    // Número de vidas
	Pontos         int    // Pontuação
	SequenceNumber int64  // Número de sequência para exactly-once
}

// UpdateStatsResponse - Resposta da atualização de estatísticas
type UpdateStatsResponse struct {
	Success bool   // Se a atualização foi bem-sucedida
	Message string // Mensagem de erro/sucesso
}

// GetGameStateRequest - Requisição para obter estado do jogo
type GetGameStateRequest struct {
	PlayerID string // ID do jogador solicitante
}

// GetGameStateResponse - Resposta com estado do jogo
type GetGameStateResponse struct {
	State   *GameState // Estado completo do jogo
	Success bool       // Se a requisição foi bem-sucedida
	Message string     // Mensagem de erro/sucesso
}

// DisconnectPlayerRequest - Requisição para desconectar jogador
type DisconnectPlayerRequest struct {
	PlayerID       string // ID do jogador
	SequenceNumber int64  // Número de sequência para exactly-once
}

// DisconnectPlayerResponse - Resposta da desconexão
type DisconnectPlayerResponse struct {
	Success bool   // Se a desconexão foi bem-sucedida
	Message string // Mensagem de erro/sucesso
}

// HeartbeatRequest - Requisição de heartbeat para manter jogador ativo
type HeartbeatRequest struct {
	PlayerID string // ID do jogador
}

// HeartbeatResponse - Resposta do heartbeat
type HeartbeatResponse struct {
	Success bool   // Se o heartbeat foi processado
	Message string // Mensagem de erro/sucesso
}
