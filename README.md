# Jogo de Terminal com Elementos Concorrentes

![CI](https://github.com/victorcloss/fppd-jogo/actions/workflows/ci.yml/badge.svg)

> **In English:** a terminal game in Go where the player moves around a map while six kinds of autonomous elements (portals, traps, ghosts, treasure, a guardian and patrolling enemies) each run in their own goroutine. They talk to the game only through channels: a buffered channel works as the mutex for the shared map, `select` with `time.After` gives timeouts, and drawing goes through a single render channel, so there are no `sync` locks anywhere. Team project for the Parallel and Distributed Processing course (FPPD) at PUCRS (Victor Closs, Pedro Wagner, Guilhermo Herter, Raul Pedroso), built on a base engine provided by the professor.

##  Visão Geral

**Participantes** : Victor Closs - Pedro Wagner - Guilhermo Herter - Raul Pedroso

Este é um jogo de terminal desenvolvido em Go que implementa elementos autônomos concorrentes usando goroutines e canais. O jogador controla um personagem (☺) que pode interagir com diversos elementos que funcionam de forma independente e concorrente.

##  Como Compilar e Executar

### Instalação
```bash
# Clone ou descompacte o projeto
cd jogo-terminal

# Inicialize o módulo Go (se necessário)
go mod init jogo
go get -u github.com/nsf/termbox-go

# Compile o projeto
go build -o jogo

# Ou use o Makefile
make build
```

### Execução
```bash
# Jogo com mapa padrão
./jogo

# Jogo com mapa específico
./jogo mapa_teste.txt
./jogo maze.txt
```

##  Controles

| Tecla | Ação |
|-------|------|
| W     | Mover para cima |
| A     | Mover para esquerda |
| S     | Mover para baixo |
| D     | Mover para direita |
| E     | Interagir com elementos |
| ESC   | Sair do jogo |

##  Elementos do Jogo

### Elementos Básicos
- **☺** - Personagem do jogador
- **▤** - Parede (bloqueia movimento)
- **♣** - Vegetação (decorativo)
- **☠** - Inimigo estático (bloqueia movimento)
- **espaço** - Área livre

### Elementos Concorrentes Autônomos

#### 1. **O** - Portal Temporal
- **Comportamento**: Aparece aleatoriamente a cada 10 segundos
- **Duração**: Permanece ativo por 7 segundos
- **Função**: Teletransporta o jogador para posição aleatória
- **Interação**: Automática ao pisar sobre o portal
- **Teste**: Aguarde aparecer um "O" no mapa e pise sobre ele

#### 2. **X** - Armadilha
- **Comportamento**: Aparece próximo ao jogador aleatoriamente
- **Duração**: Desaparece automaticamente após 6 segundos
- **Função**: Causa dano ao jogador (visual)
- **Interação**: Automática ao pisar sobre a armadilha
- **Teste**: Mova-se pelo mapa até aparecer um "X" vermelho

#### 3. **g** - Fantasma
- **Comportamento**: Alterna entre patrulha e perseguição
- **Estados**: Visível/Invisível, Patrulhar/Perseguir
- **Ativação**: Persegue quando jogador está na área direita (x > 30)
- **Teste**: Mova-se para a parte direita do mapa (após coluna 30)

#### 4. **$** - Tesouro
- **Comportamento**: Aparece aleatoriamente no mapa
- **Função**: Coletável pelo jogador
- **Interação**: Use tecla "E" quando estiver sobre o tesouro
- **Teste**: Aguarde aparecer um "$" dourado e pressione E

#### 5. **G** - Guardião
- **Comportamento**: Alterna entre dormindo e alerta
- **Ativação**: Desperta quando jogador se aproxima (área x>20, y<15)
- **Detecção**: Detecta jogador em raio de 3 células
- **Teste**: Aproxime-se da área superior direita do mapa

#### 6. **☠** - Inimigo Patrulha (melhorado)
- **Comportamento**: Move-se horizontalmente de forma autônoma
- **Padrão**: Muda direção ao encontrar obstáculos
- **Velocidade**: Move-se a cada 800ms
- **Teste**: Observe inimigos se movendo sozinhos pelo mapa

##  Como Testar as Funcionalidades

### Teste 1: Exclusão Mútua
1. Execute o jogo
2. Mova-se rapidamente pelo mapa
3. **Objetivo**: Verificar que não há corrupção visual ou travamentos
4. **Esperado**: Jogo permanece estável mesmo com múltiplos elementos ativos

### Teste 2: Portal com Timeout
1. Execute o jogo e aguarde
2. **Esperado**: Portal "O" aparece em posição aleatória
3. Pise sobre o portal
4. **Esperado**: Teletransporte para nova posição
5. Aguarde sem usar um portal
6. **Esperado**: Portal desaparece após 7 segundos

### Teste 3: Fantasma - Múltiplos Canais
1. Inicie o jogo na área esquerda (x < 30)
2. **Esperado**: Fantasma "g" em movimento aleatório
3. Mova-se para a área direita (x > 30)
4. **Esperado**: Fantasma começa a perseguir o jogador
5. Retorne para área esquerda
6. **Esperado**: Fantasma volta ao modo patrulha

### Teste 4: Sistema de Armadilhas
1. Mova-se pelo mapa por alguns segundos
2. **Esperado**: Armadilha "X" aparece próxima ao jogador
3. Pise sobre a armadilha
4. **Esperado**: Mensagem de dano exibida
5. Aguarde 6 segundos
6. **Esperado**: Armadilha desaparece automaticamente

### Teste 5: Tesouro e Interação
1. Aguarde aparecer um tesouro "$"
2. Mova-se até o tesouro
3. Pressione "E"
4. **Esperado**: Tesouro desaparece e mensagem de coleta

### Teste 6: Guardião - Detecção de Proximidade
1. Mova-se para a área superior direita (x>20, y<15)
2. **Esperado**: Mensagem "Guardião despertou!"
3. Aproxime-se do guardião "G" (dentro de 3 células)
4. **Esperado**: Mensagem "Guardião te detectou!"
5. Afaste-se da área
6. **Esperado**: Guardião volta a dormir após timeout

### Teste 7: Comunicação Entre Elementos
1. Observe a coordenação automática entre elementos
2. **Esperado**: 
   - Fantasma reage à posição do jogador
   - Armadilhas aparecem baseadas na localização
   - Guardar desperta em área específica
   - Sistema de controle central coordena tudo

### Teste 8: Sistema Completo
1. Execute: `./jogo mapa_teste.txt` (mapa otimizado para testes)
2. Explore todas as áreas marcadas no mapa
3. **Áreas de Teste**:
   - **Área Segura** (esquerda): Inimigo patrulha visível
   - **Área Central**: Portais e tesouros aparecem
   - **Área do Guardião** (superior direita): Guardião ativo
   - **Área do Fantasma** (direita): Perseguição ativa

##  Status dos Elementos

Durante o jogo, observe a barra de status para feedback:
- Mensagens de interação
- Estado dos elementos
- Confirmações de ações

##  Resolução de Problemas

### Elementos não aparecem
- Aguarde alguns segundos (elementos têm timers diferentes)
- Mova-se pelo mapa para ativar sistemas
- Verifique se está na área correta para cada elemento

### Tela corrompida
- Redimensione o terminal para pelo menos 80x25
- Use terminal com suporte UTF-8
- Pressione Ctrl+C e reinicie se necessário

### Performance
- Terminal menor melhora performance
- Feche outras aplicações pesadas
- Use mapa menor para testes rápidos

## 📁 Arquivos do Projeto

- `main.go` - Loop principal e inicialização
- `jogo.go` - Estruturas e lógica do jogo  
- `personagem.go` - Controle do jogador
- `elementos.go` - Elementos concorrentes
- `interface.go` - Renderização e entrada
- `mapa.txt` - Mapa padrão
- `mapa_teste.txt` - Mapa otimizado para testes
- `maze.txt` - Labirinto complexo

##  Objetivos de Aprendizado Demonstrados

1. **Concorrência**: Múltiplas goroutines executando simultaneamente
2. **Sincronização**: Exclusão mútua usando apenas canais
3. **Comunicação**: Troca de mensagens entre elementos
4. **Timeout**: Operações com limite de tempo
5. **Select**: Escuta de múltiplos canais simultaneamente
6. **Coordenação**: Sistema de controle central

##  Desenvolvimento

- **Linguagem**: Go 1.21+
- **Biblioteca**: termbox-go para interface terminal
- **Arquitetura**: Sistema de atores com comunicação por mensagens
- **Concorrência**: Goroutines + Canais (sem mutexes)