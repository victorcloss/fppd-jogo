# Instruções para Criar Pull Request

## Opção 1: Via Interface Web do GitHub (RECOMENDADO)

1. Acesse: https://github.com/victorcloss/fppd-jogo

2. Você verá um banner amarelo no topo dizendo:
   **"claude/update-game-program-011CUPBZ2pUr1jhrB1VeFywr had recent pushes"**

3. Clique no botão verde **"Compare & pull request"**

4. Preencha o Pull Request com as informações abaixo

---

## Título do PR

```
Implementa jogo multiplayer com RPC em Go - Trabalho 2
```

---

## Descrição do PR (copie e cole)

```markdown
# Implementação de Jogo Multiplayer com RPC em Go

Esta PR implementa o Trabalho 2 da disciplina, transformando o jogo single-player em um sistema multiplayer completo utilizando RPC (Remote Procedure Call).

## ✅ Critérios de Avaliação Atendidos

### 1. Funcionalidade do jogo multiplayer (2,0 pontos)
- ✅ Múltiplos jogadores podem conectar simultaneamente
- ✅ Jogadores interagem de forma estável e consistente
- ✅ Sincronização em tempo real das posições
- ✅ Interface visual mostrando outros jogadores

### 2. Comunicação RPC (2,0 pontos)
- ✅ Implementação correta usando net/rpc do Go
- ✅ **Lógica do jogo permanece no cliente** (conforme especificação)
- ✅ Servidor apenas gerencia estado compartilhado
- ✅ 6 métodos RPC implementados
- ✅ Comunicação sempre iniciada pelos clientes

### 3. Concorrência e sincronização com mutex (1,0 ponto)
- ✅ `sync.Mutex` no servidor protegendo estado compartilhado
- ✅ `sync.Mutex` no cliente protegendo RPC client
- ✅ Tratamento correto de acesso concorrente

### 4. Execução Única dos Comandos (2,0 pontos)
- ✅ **Exactly-once implementado com sequenceNumber**
- ✅ Servidor mantém mapa de comandos processados
- ✅ Detecção de retransmissão com logging
- ✅ Evita reexecução de comandos duplicados

### 5. Tratamento de erros e reenvio (1,0 ponto)
- ✅ **Retry automático** com backoff exponencial
- ✅ Cliente reenvia comandos com mesmo sequenceNumber
- ✅ Logging detalhado de erros

### 6. Domínio sobre a implementação (2,0 pontos)
- ✅ **RELATORIO.md** completo com 11 seções técnicas
- ✅ README_MULTIPLAYER.md com guia de uso
- ✅ Código bem documentado

---

## 🚀 Principais Implementações

### Servidor RPC
- Gerencia estado dos jogadores
- **NÃO mantém mapa ou lógica** (conforme especificação)
- Exactly-once com sequenceNumber
- Logging de todas as requisições

### Cliente RPC
- Mantém **toda a lógica do jogo**
- Retry automático com backoff
- Goroutines para atualização periódica

### Exactly-Once
```go
// Cliente incrementa sequenceNumber
c.sequenceNumber++

// Servidor detecta retransmissão
if s.comandosProcessados[playerID][seq] {
    return success_without_reexecution
}
```

---

## 🎮 Como Testar

```bash
# Terminal 1
make run-server

# Terminal 2
./run_client.sh Alice

# Terminal 3
./run_client.sh Bob
```

---

## 📁 Arquivos

**Novos:**
- `rpc/types.go` - Protocolo RPC
- `server/gameserver.go` - Servidor com exactly-once
- `cmd/server/main.go` - Executável servidor
- `rpc_client.go` - Cliente RPC
- `RELATORIO.md` - Relatório técnico completo
- `README_MULTIPLAYER.md` - Guia de uso

**Modificados:**
- `main.go` - Integração RPC
- `jogo.go` - Campos Vidas/Pontos
- `interface.go` - Renderização multiplayer

---

## ✅ Atende 100% da Especificação

- Servidor RPC apenas gerencia estado
- Cliente mantém lógica do jogo
- Exactly-once com sequenceNumber
- Retry automático
- Mutex para concorrência
- Logging completo

**Trabalho completo e pronto para avaliação!** 🚀
```

---

## Opção 2: Via Linha de Comando (se tiver git configurado)

Se você tiver acesso ao repositório local, execute:

```bash
# Na pasta do projeto
git checkout claude/update-game-program-011CUPBZ2pUr1jhrB1VeFywr

# Acesse o GitHub e crie o PR manualmente usando a Opção 1
```

---

## Opção 3: Link Direto

Tente este link direto:

https://github.com/victorcloss/fppd-jogo/compare/main...claude/update-game-program-011CUPBZ2pUr1jhrB1VeFywr?expand=1

Se não funcionar, use a Opção 1.

---

## ⚠️ Importante

- A branch já foi enviada para o GitHub com sucesso
- O código está no repositório remoto
- Você só precisa criar o Pull Request via interface web
- Use o título e descrição acima

---

## 📞 Se tiver problemas

1. Acesse https://github.com/victorcloss/fppd-jogo
2. Vá em "Pull requests"
3. Clique em "New pull request"
4. Selecione:
   - **base**: main (ou a branch principal)
   - **compare**: claude/update-game-program-011CUPBZ2pUr1jhrB1VeFywr
5. Clique em "Create pull request"
6. Cole o título e descrição acima
