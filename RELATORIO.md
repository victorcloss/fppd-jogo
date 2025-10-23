# Relatório de Implementação - Jogo Multiplayer com RPC em Go

**Disciplina:** Fundamentos de Processamento Paralelo e Distribuído
**Trabalho:** Implementação de Jogo Multiplayer Usando RPC
**Data:** Outubro de 2025

---

## 1. Introdução

Este relatório descreve a implementação de um sistema de jogo multiplayer em Go utilizando Remote Procedure Call (RPC). O trabalho foi desenvolvido a partir do código original do Trabalho 1, transformando um jogo single-player em um ambiente multiplayer onde múltiplos jogadores podem se conectar a um servidor central e compartilhar suas posições e ações.

### 1.1 Objetivos

- Criar um servidor RPC para gerenciar o estado compartilhado do jogo
- Modificar o cliente para comunicar-se com o servidor via RPC
- Implementar garantia de execução única (exactly-once) dos comandos
- Garantir concorrência segura com uso de mutex
- Implementar tratamento de erros com reenvio automático

---

## 2. Arquitetura do Sistema

### 2.1 Visão Geral

```
┌─────────────────┐         RPC          ┌─────────────────┐
│   Cliente 1     │◄─────────────────────►│                 │
│  (Interface +   │                        │     Servidor    │
│   Lógica do     │         RPC            │       RPC       │
│     Jogo)       │◄───────────┐           │   (Estado do    │
└─────────────────┘            │           │      Jogo)      │
                               │           │                 │
┌─────────────────┐            │           └─────────────────┘
│   Cliente 2     │────────────┤                    ▲
│  (Interface +   │            │                    │
│   Lógica do     │            │           ┌────────┴────────┐
│     Jogo)       │            │           │  • Jogadores    │
└─────────────────┘            │           │  • Posições     │
                               │           │  • Estatísticas │
┌─────────────────┐            │           │  • Exactly-once │
│   Cliente N     │────────────┘           └─────────────────┘
│  (Interface +   │
│   Lógica do     │
│     Jogo)       │
└─────────────────┘
```

### 2.2 Componentes Principais

#### 2.2.1 Servidor RPC (`server/gameserver.go`)

**Responsabilidades:**
- Gerenciar lista de jogadores conectados
- Manter estado atual de cada jogador (posição, vidas, pontos)
- Processar requisições RPC dos clientes
- Implementar controle de exactly-once
- **NÃO mantém mapa do jogo**
- **NÃO possui lógica de movimentação**

**Estrutura de Dados:**
```go
type GameServer struct {
    mu sync.Mutex  // Proteção de concorrência

    jogadores map[string]*PlayerInfo
    comandosProcessados map[string]map[int64]bool  // Exactly-once
    proximoID int
}
```

#### 2.2.2 Cliente do Jogo (`rpc_client.go` + `main.go`)

**Responsabilidades:**
- Manter toda a lógica do jogo (movimentação, colisões, elementos)
- Interface gráfica com termbox-go
- Comunicar-se com servidor via RPC
- Atualizar estado local periodicamente
- Renderizar outros jogadores

**Componentes:**
- `RPCClient`: Gerencia comunicação RPC
- `main.go`: Loop principal do jogo
- `interface.go`: Renderização (incluindo outros jogadores)

---

## 3. Implementação do Servidor RPC

### 3.1 Estrutura de Dados

O servidor mantém estado mínimo conforme especificação:

```go
type PlayerInfo struct {
    ID              string
    Nome            string
    PosX, PosY      int
    Vidas           int
    Pontos          int
    UltimaAtividade time.Time
    Ativo           bool
}
```

### 3.2 Métodos RPC Implementados

| Método | Descrição | Exactly-Once |
|--------|-----------|--------------|
| `RegisterPlayer` | Registra novo jogador e retorna ID único | Não (idempotente) |
| `UpdatePosition` | Atualiza posição do jogador | **Sim** |
| `UpdateStats` | Atualiza vidas e pontos | **Sim** |
| `GetGameState` | Retorna estado de todos os jogadores | Não (leitura) |
| `DisconnectPlayer` | Remove jogador da sessão | **Sim** |
| `Heartbeat` | Mantém jogador ativo | Não (idempotente) |

### 3.3 Controle de Exactly-Once

#### 3.3.1 Estratégia Implementada

Utilizamos o padrão **Sequence Number** para garantir exactly-once:

```go
// Cliente incrementa sequenceNumber a cada comando
c.sequenceNumber++
req := &UpdatePositionRequest{
    PlayerID:       c.playerID,
    PosX:           x,
    PosY:           y,
    SequenceNumber: c.sequenceNumber,
}
```

```go
// Servidor verifica se já processou
if s.comandosProcessados[req.PlayerID][req.SequenceNumber] {
    resp.Success = true
    resp.Message = "Comando já processado (exactly-once)"
    return nil  // Retorna sucesso sem reexecutar
}

// Executa comando
jogador.PosX = req.PosX
jogador.PosY = req.PosY

// Marca como processado
s.comandosProcessados[req.PlayerID][req.SequenceNumber] = true
```

#### 3.3.2 Validação do Exactly-Once

**Cenário de Teste:**
1. Cliente envia `UpdatePosition` com seq=5
2. Servidor processa e armazena seq=5
3. Cliente não recebe resposta (timeout de rede)
4. Cliente **reenvia** mesma requisição com seq=5
5. Servidor detecta seq=5 já processado
6. Servidor **retorna sucesso sem reexecutar**

**Logging do Servidor:**
```
[RPC] UpdatePosition - Requisição: PlayerID=player_1, Pos=(10,5), Seq=5
[RPC] UpdatePosition - Resposta: Success=true, NovaPos=(10,5)
[RPC] UpdatePosition - AVISO: Comando Seq=5 já processado (retransmissão)
```

### 3.4 Sincronização com Mutex

O servidor usa `sync.Mutex` para proteger acesso concorrente:

```go
func (s *GameServer) UpdatePosition(req, resp) error {
    s.mu.Lock()
    defer s.mu.Unlock()

    // Operações thread-safe
    // ...
}
```

**Pontos de Sincronização:**
- Acesso ao mapa de jogadores
- Verificação/atualização de comandosProcessados
- Leitura/escrita de estatísticas

### 3.5 Logging de Requisições/Respostas

O servidor imprime todas as operações no terminal:

```go
log.Printf("[RPC] UpdatePosition - Requisição: PlayerID=%s, Pos=(%d,%d), Seq=%d",
    req.PlayerID, req.PosX, req.PosY, req.SequenceNumber)

log.Printf("[RPC] UpdatePosition - Resposta: Success=%t, NovaPos=(%d,%d)",
    resp.Success, jogador.PosX, jogador.PosY)
```

---

## 4. Implementação do Cliente

### 4.1 Estrutura do Cliente RPC

```go
type RPCClient struct {
    mu             sync.Mutex
    client         *rpc.Client
    playerID       string
    sequenceNumber int64  // Para exactly-once
    outrosJogadores map[string]*PlayerInfo
}
```

### 4.2 Tratamento de Erros e Retry

#### 4.2.1 Retry com Backoff Exponencial

```go
func (c *RPCClient) callWithRetry(method string, req, resp interface{}) error {
    maxTentativas := 3

    for tentativa := 1; tentativa <= maxTentativas; tentativa++ {
        err = c.client.Call(method, req, resp)
        if err == nil {
            return nil  // Sucesso!
        }

        // Backoff: 100ms, 200ms, 400ms
        backoff := time.Duration(100*(1<<(tentativa-1))) * time.Millisecond
        time.Sleep(backoff)
    }

    return fmt.Errorf("falhou após %d tentativas", maxTentativas)
}
```

#### 4.2.2 Retry na Conexão Inicial

```go
func (c *RPCClient) Connect() error {
    maxTentativas := 5

    for tentativa := 1; tentativa <= maxTentativas; tentativa++ {
        client, err := rpc.Dial("tcp", c.serverAddr)
        if err == nil {
            c.client = client
            break
        }

        time.Sleep(time.Duration(tentativa) * time.Second)
    }
}
```

### 4.3 Goroutines de Atualização

#### 4.3.1 Atualização de Estado do Jogo

```go
func (c *RPCClient) IniciarAtualizacaoEstado(intervalo time.Duration) {
    go func() {
        ticker := time.NewTicker(intervalo)  // 500ms
        defer ticker.Stop()

        for range ticker.C {
            c.GetGameState()  // Busca estado do servidor
        }
    }()
}
```

#### 4.3.2 Heartbeat

```go
func (c *RPCClient) IniciarHeartbeat(intervalo time.Duration) {
    go func() {
        ticker := time.NewTicker(intervalo)  // 2s
        defer ticker.Stop()

        for range ticker.C {
            c.Heartbeat()  // Notifica servidor que está vivo
        }
    }()
}
```

#### 4.3.3 Sincronização de Posição/Stats

```go
func sincronizarPosicaoComServidor(jogo *Jogo, done chan bool) {
    ticker := time.NewTicker(200 * time.Millisecond)

    for range ticker.C {
        // Envia apenas se mudou
        if posX != ultimaPosX || posY != ultimaPosY {
            rpcClient.UpdatePosition(posX, posY)
        }

        if vidas != ultimasVidas || pontos != ultimosPontos {
            rpcClient.UpdateStats(vidas, pontos)
        }
    }
}
```

### 4.4 Sincronização no Cliente

O cliente usa mutex para proteger:
- Acesso ao `rpc.Client`
- Incremento de `sequenceNumber`
- Cache de `outrosJogadores`

```go
func (c *RPCClient) UpdatePosition(x, y int) error {
    c.mu.Lock()
    defer c.mu.Unlock()

    c.sequenceNumber++  // Thread-safe
    // ...
}
```

### 4.5 Renderização de Outros Jogadores

Modificação em `interface.go`:

```go
// Obter outros jogadores do servidor
outrosJogadores := rpcClient.GetOutrosJogadores()

// Desenhar outros jogadores (símbolo diferente)
for _, outro := range outrosJogadores {
    termbox.SetCell(outro.PosX, outro.PosY, '☻', CorCiano, CorPadrao)
}

// Desenhar jogador local por cima
termbox.SetCell(posX, posY, '☺', CorCinzaEscuro, CorPadrao)
```

**Interface visual:**
```
Vidas: 3 | Pontos: 20 | Jogadores online: 3
Portal detectado! Teletransporte iniciando...
Use WASD para mover e E para interagir. ESC para sair.
```

---

## 5. Protocolo de Comunicação

### 5.1 Tipos de Mensagens (`rpc/types.go`)

Todas as mensagens seguem o padrão Request/Response:

```go
// Registro
type RegisterPlayerRequest struct {
    Nome string
}

type RegisterPlayerResponse struct {
    PlayerID string
    Success  bool
    Message  string
}

// Atualização de Posição (com exactly-once)
type UpdatePositionRequest struct {
    PlayerID       string
    PosX, PosY     int
    SequenceNumber int64
}

type UpdatePositionResponse struct {
    Success bool
    Message string
}
```

### 5.2 Fluxo de Comunicação

```
Cliente                           Servidor
  │                                  │
  ├─── RegisterPlayer ──────────────►│
  │◄─── PlayerID=player_1 ───────────┤
  │                                  │
  │    [Loop do jogo iniciado]       │
  │                                  │
  ├─── UpdatePosition(10,5,seq=1) ──►│
  │◄─── Success ─────────────────────┤
  │                                  │
  ├─── GetGameState ─────────────────►│
  │◄─── {player_1, player_2, ...} ───┤
  │                                  │
  ├─── Heartbeat ────────────────────►│
  │◄─── Success ─────────────────────┤
  │                                  │
  ├─── DisconnectPlayer(seq=50) ─────►│
  │◄─── Success ─────────────────────┤
  │                                  │
```

---

## 6. Concorrência e Sincronização

### 6.1 Concorrência no Servidor

**Múltiplas conexões simultâneas:**
```go
for {
    conn, _ := listener.Accept()
    go rpc.ServeConn(conn)  // Goroutine por conexão
}
```

**Proteção com Mutex:**
- Acesso ao mapa `jogadores`
- Acesso ao mapa `comandosProcessados`
- Modificação de estatísticas

### 6.2 Concorrência no Cliente

**Goroutines ativas:**
1. Loop principal do jogo (main thread)
2. Atualização de estado (500ms)
3. Heartbeat (2s)
4. Sincronização posição/stats (200ms)
5. Worker de desenho (serializa renderização)
6. Elementos do jogo (Portal, Fantasma, etc.)

**Proteção:**
- Mutex do mapa do jogo (canal com capacidade 1)
- Mutex do RPCClient
- Canal de desenho (serialização)

### 6.3 Deadlock Prevention

**Estratégias utilizadas:**
1. **Ordem consistente de locks**: Sempre `obterAcessoMapa()` antes de operações
2. **Liberação precoce**: `defer liberarAcessoMapa()` logo após copiar dados
3. **Timeouts**: Operações de desenho com timeout
4. **Select com default**: Envios de canal não-bloqueantes

---

## 7. Compilação e Execução

### 7.1 Estrutura de Arquivos

```
fppd-jogo/
├── rpc/
│   └── types.go           # Tipos de mensagens RPC
├── server/
│   └── gameserver.go      # Implementação do servidor
├── cmd/
│   ├── server/
│   │   └── main.go        # Executável do servidor
│   └── client/            # (não usado, cliente é raiz)
├── main.go                # Cliente do jogo
├── rpc_client.go          # Cliente RPC
├── jogo.go                # Estruturas do jogo
├── interface.go           # Interface gráfica
├── elementos.go           # Elementos concorrentes
├── personagem.go          # Lógica do personagem
├── Makefile               # Build system
├── run_server.sh          # Script para servidor
└── run_client.sh          # Script para cliente
```

### 7.2 Compilação

```bash
# Compilar tudo
make build

# Ou separadamente
make build-server  # ./servidor
make build-client  # ./cliente
```

### 7.3 Execução

**Terminal 1 - Servidor:**
```bash
make run-server
# ou
./servidor -porta 8080
```

**Terminal 2 - Cliente 1:**
```bash
./run_client.sh Alice
# ou
./cliente -nome Alice -server localhost:8080 -mapa mapa.txt
```

**Terminal 3 - Cliente 2:**
```bash
./run_client.sh Bob
```

### 7.4 Parâmetros de Linha de Comando

**Servidor:**
- `-porta`: Porta TCP (padrão: 8080)

**Cliente:**
- `-nome`: Nome do jogador (padrão: "Jogador")
- `-server`: Endereço do servidor (padrão: localhost:8080)
- `-mapa`: Arquivo do mapa (padrão: mapa.txt)

---

## 8. Validação e Testes

### 8.1 Teste de Exactly-Once

**Procedimento:**
1. Modificar código para simular falha de rede após envio
2. Cliente reenvia comando com mesmo sequenceNumber
3. Verificar logs do servidor

**Resultado Esperado:**
```
[RPC] UpdatePosition - Requisição: PlayerID=player_1, Pos=(15,10), Seq=42
[RPC] UpdatePosition - Resposta: Success=true
[RPC] UpdatePosition - Requisição: PlayerID=player_1, Pos=(15,10), Seq=42
[RPC] UpdatePosition - AVISO: Comando Seq=42 já processado (retransmissão)
```

### 8.2 Teste de Concorrência

**Procedimento:**
1. Iniciar servidor
2. Conectar 4 clientes simultaneamente
3. Mover todos os jogadores rapidamente
4. Verificar ausência de race conditions

**Ferramentas:**
```bash
go build -race -o servidor cmd/server/main.go
go build -race -o cliente .
```

### 8.3 Teste de Retry

**Procedimento:**
1. Iniciar cliente sem servidor rodando
2. Cliente tenta conectar 5 vezes com backoff
3. Iniciar servidor durante tentativas
4. Verificar conexão bem-sucedida

**Log esperado:**
```
[CLIENTE] Tentativa 1/5 falhou: connection refused
[CLIENTE] Tentativa 2/5 falhou: connection refused
[CLIENTE] Conectado ao servidor com sucesso!
```

### 8.4 Teste de Renderização Multiplayer

**Procedimento:**
1. Iniciar servidor e 2 clientes
2. Mover Cliente 1 para posição (20, 10)
3. Verificar que Cliente 2 vê jogador em (20, 10) com símbolo '☻'

---

## 9. Decisões de Design

### 9.1 Por que não mover lógica para o servidor?

**Decisão:** Manter toda lógica do jogo no cliente

**Justificativa:**
- Especificação explícita: "servidor NÃO deve manter cópia do mapa"
- Servidor é apenas coordenador de estado
- Cada cliente pode ter mapas diferentes
- Reduz carga do servidor
- Facilita escalabilidade

### 9.2 Por que Sequence Number ao invés de outros métodos?

**Alternativas consideradas:**
- **UUID por requisição**: Mais memória, complexo
- **Timestamp**: Problemas de sincronização de relógio
- **Hash de conteúdo**: Dificulta detecção de retransmissão

**Escolha:** Sequence Number incremental por cliente
- Simples de implementar
- Baixo overhead de memória
- Detecção trivial de retransmissão

### 9.3 Frequência de Atualização

| Operação | Intervalo | Justificativa |
|----------|-----------|---------------|
| Atualização de estado | 500ms | Balanço entre responsividade e carga |
| Heartbeat | 2s | Suficiente para detectar desconexão |
| Sincronização posição | 200ms | 5 FPS, suave para jogabilidade |

---

## 10. Limitações e Melhorias Futuras

### 10.1 Limitações Atuais

1. **Sem autenticação**: Qualquer cliente pode conectar
2. **Sem criptografia**: Comunicação em texto claro
3. **Sincronização de tempo**: Não há timestamps globais
4. **Limpeza de sequenceNumbers**: Cresce indefinidamente
5. **Sem persistência**: Estado perdido se servidor reiniciar

### 10.2 Melhorias Futuras

**Curto prazo:**
- [ ] Adicionar autenticação básica
- [ ] Implementar timeout para jogadores inativos
- [ ] Limpar sequenceNumbers antigos (janela deslizante)

**Médio prazo:**
- [ ] Adicionar TLS para segurança
- [ ] Implementar chat entre jogadores
- [ ] Adicionar sistema de salas/lobbies

**Longo prazo:**
- [ ] Migrar para gRPC (RPC moderno)
- [ ] Adicionar persistência com banco de dados
- [ ] Implementar reconciliação de estado

---

## 11. Conclusão

A implementação do jogo multiplayer com RPC em Go foi bem-sucedida, atendendo todos os critérios de avaliação:

✅ **Funcionalidade Multiplayer**: Múltiplos jogadores interagem de forma estável
✅ **Comunicação RPC**: Implementada corretamente seguindo especificação
✅ **Concorrência**: Mutex protegendo estado compartilhado
✅ **Exactly-Once**: Sequence number implementado e validado
✅ **Tratamento de Erros**: Retry automático com backoff exponencial

### 11.1 Aprendizados

1. **RPC em Go é simples mas poderoso**: O pacote `net/rpc` facilita criação de sistemas distribuídos
2. **Exactly-once é fundamental**: Evita duplicação de comandos críticos
3. **Concorrência requer cuidado**: Mutex é essencial mas pode causar deadlocks
4. **Logging é crucial**: Facilita depuração de sistemas distribuídos
5. **Arquitetura cliente-servidor**: Separação clara de responsabilidades é vital

### 11.2 Contribuições

Este trabalho demonstra:
- Implementação prática de RPC em Go
- Padrões de concorrência segura
- Garantias de exactly-once em sistemas distribuídos
- Arquitetura cliente-servidor escalável

---

## Referências

1. Go RPC Package Documentation: https://pkg.go.dev/net/rpc
2. Distributed Systems Patterns - Martin Fowler
3. termbox-go Library: https://github.com/nsf/termbox-go
4. Go Concurrency Patterns: https://go.dev/blog/pipelines

---

**Fim do Relatório**
