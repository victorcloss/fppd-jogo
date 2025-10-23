# Jogo Multiplayer com RPC em Go

**Trabalho 2 - Fundamentos de Processamento Paralelo e Distribuído**

Sistema de jogo multiplayer implementado em Go utilizando Remote Procedure Call (RPC), permitindo que múltiplos jogadores se conectem a um servidor central e compartilhem suas posições e ações.

## Características

- ✅ Servidor RPC centralizado para gerenciar estado do jogo
- ✅ Múltiplos clientes podem jogar simultaneamente
- ✅ Garantia de execução única (exactly-once) com sequenceNumber
- ✅ Tratamento de erros com retry automático
- ✅ Sincronização com mutex (cliente e servidor)
- ✅ Interface terminal com visualização de outros jogadores
- ✅ Comunicação iniciada sempre pelos clientes

## Requisitos

- Go 1.23 ou superior
- Terminal com suporte a cores
- Linux/macOS (Windows pode precisar de ajustes)

## Instalação

```bash
# Clonar repositório
git clone <url-do-repositorio>
cd fppd-jogo

# Instalar dependências
go mod tidy

# Compilar servidor e cliente
make build
```

## Execução Rápida

### Opção 1: Usando Scripts

**Terminal 1 - Servidor:**
```bash
make run-server
```

**Terminal 2 - Cliente 1:**
```bash
./run_client.sh Alice
```

**Terminal 3 - Cliente 2:**
```bash
./run_client.sh Bob
```

**Terminal 4 - Cliente 3:**
```bash
./run_client.sh Carol
```

### Opção 2: Execução Manual

**Servidor:**
```bash
./servidor -porta 8080
```

**Cliente:**
```bash
./cliente -nome "Seu Nome" -server localhost:8080 -mapa mapa.txt
```

## Parâmetros

### Servidor

```bash
./servidor [opções]
```

| Parâmetro | Padrão | Descrição |
|-----------|--------|-----------|
| `-porta` | 8080 | Porta TCP para escutar conexões |

### Cliente

```bash
./cliente [opções]
```

| Parâmetro | Padrão | Descrição |
|-----------|--------|-----------|
| `-nome` | "Jogador" | Nome do jogador |
| `-server` | localhost:8080 | Endereço do servidor (host:porta) |
| `-mapa` | mapa.txt | Arquivo do mapa do jogo |

## Controles

- **W/A/S/D**: Movimentação (cima/esquerda/baixo/direita)
- **E**: Interagir com elementos
- **ESC**: Sair do jogo

## Interface

```
▤▤▤▤▤▤▤▤▤▤▤▤▤▤▤▤▤▤▤▤▤▤
▤                     ▤
▤   ☺ (você)         ▤    ☺ - Você
▤   ☻ (outro)        ▤    ☻ - Outros jogadores
▤   O (portal)       ▤    ☠ - Inimigo
▤   $ (tesouro)      ▤    O - Portal
▤   ☠ (inimigo)      ▤    $ - Tesouro
▤                     ▤    X - Armadilha
▤▤▤▤▤▤▤▤▤▤▤▤▤▤▤▤▤▤▤▤▤▤

Vidas: 3 | Pontos: 20 | Jogadores online: 3
Portal detectado! Teletransporte iniciando...
Use WASD para mover e E para interagir. ESC para sair.
```

## Arquitetura

### Servidor (`server/gameserver.go`)

- Gerencia sessão de jogo
- Mantém estado dos jogadores (posição, vidas, pontos)
- **NÃO mantém mapa do jogo**
- **NÃO possui lógica de movimentação**
- Implementa exactly-once com sequenceNumber
- Usa `sync.Mutex` para concorrência
- Imprime todas as requisições no terminal

### Cliente (`main.go`, `rpc_client.go`)

- Mantém toda a lógica do jogo
- Interface gráfica com termbox-go
- Conecta ao servidor via RPC
- Goroutines para:
  - Atualização de estado (500ms)
  - Heartbeat (2s)
  - Sincronização posição/stats (200ms)

## Protocolo RPC

### Métodos Disponíveis

| Método | Descrição | Exactly-Once |
|--------|-----------|--------------|
| `RegisterPlayer` | Registra novo jogador | Não |
| `UpdatePosition` | Atualiza posição do jogador | **Sim** |
| `UpdateStats` | Atualiza vidas e pontos | **Sim** |
| `GetGameState` | Obtém estado de todos os jogadores | Não |
| `DisconnectPlayer` | Remove jogador da sessão | **Sim** |
| `Heartbeat` | Mantém jogador ativo | Não |

### Exemplo de Uso (Interno)

```go
// Cliente incrementa sequenceNumber
c.sequenceNumber++

// Envia comando com número de sequência
req := &UpdatePositionRequest{
    PlayerID:       "player_1",
    PosX:           10,
    PosY:           5,
    SequenceNumber: c.sequenceNumber,
}

// Servidor verifica se já processou
if alreadyProcessed(req.SequenceNumber) {
    return success_without_reexecution
}

// Executa e marca como processado
execute_command()
mark_as_processed(req.SequenceNumber)
```

## Garantia de Exactly-Once

### Como Funciona

1. Cliente mantém contador `sequenceNumber`
2. Cada comando mutável recebe um número de sequência único
3. Servidor armazena quais sequenceNumbers já foram processados
4. Em caso de retry, servidor detecta duplicata e não reexecuta

### Exemplo de Log

```
[RPC] UpdatePosition - Requisição: PlayerID=player_1, Pos=(10,5), Seq=42
[RPC] UpdatePosition - Resposta: Success=true, NovaPos=(10,5)

[RPC] UpdatePosition - Requisição: PlayerID=player_1, Pos=(10,5), Seq=42
[RPC] UpdatePosition - AVISO: Comando Seq=42 já processado (retransmissão)
```

## Tratamento de Erros

### Retry Automático

- **Conexão inicial**: 5 tentativas com backoff linear (1s, 2s, 3s, 4s, 5s)
- **Chamadas RPC**: 3 tentativas com backoff exponencial (100ms, 200ms, 400ms)

### Exemplo

```go
maxTentativas := 3
for tentativa := 1; tentativa <= maxTentativas; tentativa++ {
    err = rpc.Call(method, req, resp)
    if err == nil {
        return nil  // Sucesso
    }

    backoff := 100ms * (2^(tentativa-1))
    time.Sleep(backoff)
}
```

## Estrutura de Diretórios

```
fppd-jogo/
├── rpc/
│   └── types.go              # Tipos de mensagens RPC
├── server/
│   └── gameserver.go         # Servidor RPC
├── cmd/
│   └── server/
│       └── main.go           # Executável do servidor
├── main.go                   # Cliente (entrada principal)
├── rpc_client.go             # Cliente RPC
├── jogo.go                   # Estruturas do jogo
├── interface.go              # Interface gráfica
├── elementos.go              # Elementos concorrentes
├── personagem.go             # Lógica do personagem
├── Makefile                  # Build system
├── run_server.sh             # Script servidor
├── run_client.sh             # Script cliente
├── RELATORIO.md              # Relatório detalhado
└── README_MULTIPLAYER.md     # Este arquivo
```

## Compilação

```bash
# Compilar tudo
make build

# Compilar apenas servidor
make build-server

# Compilar apenas cliente
make build-client

# Limpar executáveis
make clean

# Ajuda
make help
```

## Logs

### Servidor

Os logs do servidor são exibidos diretamente no terminal onde foi executado:

```
[SERVIDOR] Inicializando servidor de jogo...
[SERVIDOR] Servidor RPC registrado com sucesso
[SERVIDOR] Servidor de jogo multiplayer iniciado na porta 8080
[SERVIDOR] Aguardando conexões de clientes...
[SERVIDOR] Nova conexão recebida de: 127.0.0.1:54321
[RPC] RegisterPlayer - Requisição recebida: Nome=Alice
[RPC] RegisterPlayer - Resposta: PlayerID=player_1, Success=true
```

### Cliente

Os logs do cliente são salvos em `cliente.log`:

```bash
tail -f cliente.log
```

Exemplo:
```
[CLIENTE] Conectando ao servidor localhost:8080...
[CLIENTE] Conectado ao servidor com sucesso!
[CLIENTE] Registrado com sucesso! PlayerID: player_1
```

## Testes

### Teste de Múltiplos Jogadores

1. Abrir 4 terminais
2. Terminal 1: `make run-server`
3. Terminal 2-4: `./run_client.sh Jogador1`, `./run_client.sh Jogador2`, etc.
4. Mover os jogadores e verificar sincronização

### Teste de Exactly-Once

1. Conectar cliente ao servidor
2. Mover jogador várias vezes rapidamente
3. Verificar logs do servidor para mensagens de "já processado"

### Teste de Resiliência

1. Iniciar cliente sem servidor
2. Cliente tenta conectar várias vezes
3. Iniciar servidor durante tentativas
4. Cliente conecta automaticamente

## Troubleshooting

### "connection refused"

- Verificar se servidor está rodando
- Verificar porta correta (padrão: 8080)
- Verificar firewall

### "jogador não encontrado"

- Servidor pode ter reiniciado
- Reconectar cliente

### Interface não renderiza corretamente

- Terminal muito pequeno (mínimo 80x24)
- Verificar suporte a cores do terminal
- Tentar outro terminal emulator

## Performance

### Configurações Recomendadas

- **Servidor**: 1 CPU core suficiente para ~50 jogadores
- **Cliente**: Terminal responsivo
- **Rede**: Latência < 100ms recomendado

### Otimizações Implementadas

- Sincronização otimista (envia apenas se mudou)
- Cache local de outros jogadores
- Liberação precoce de locks
- Buffering de canais

## Contribuindo

Para contribuir com o projeto:

1. Fork o repositório
2. Criar branch para feature (`git checkout -b feature/nova-feature`)
3. Commit das mudanças (`git commit -am 'Adiciona nova feature'`)
4. Push para branch (`git push origin feature/nova-feature`)
5. Criar Pull Request

## Licença

Este projeto foi desenvolvido para fins educacionais como parte da disciplina de Fundamentos de Processamento Paralelo e Distribuído.

## Autores

- **Victor Closs** - Implementação completa do sistema multiplayer RPC

## Agradecimentos

- Professor da disciplina pela especificação detalhada
- Comunidade Go pela documentação excelente
- Biblioteca termbox-go pelos autores

---

**Para mais detalhes técnicos, consulte o arquivo `RELATORIO.md`**
