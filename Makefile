.PHONY: all build build-server build-client clean distclean run-server help

all: build

# Compila ambos (servidor e cliente)
build: build-server build-client

# Compila apenas o servidor RPC
build-server:
	@echo "Compilando servidor RPC..."
	go build -o servidor cmd/server/main.go
	@echo "Servidor compilado: ./servidor"

# Compila apenas o cliente do jogo
build-client:
	@echo "Compilando cliente do jogo..."
	go build -o cliente .
	@echo "Cliente compilado: ./cliente"

# Limpa os executáveis
clean:
	rm -f servidor cliente jogo *.log

# Limpa tudo incluindo dependências
distclean: clean
	rm -f go.mod go.sum

# Executa o servidor
run-server: build-server
	./run_server.sh

# Mostra ajuda
help:
	@echo "=========================================="
	@echo "  Makefile - Jogo Multiplayer RPC"
	@echo "=========================================="
	@echo ""
	@echo "Targets disponíveis:"
	@echo "  make build         - Compila servidor e cliente"
	@echo "  make build-server  - Compila apenas o servidor"
	@echo "  make build-client  - Compila apenas o cliente"
	@echo "  make run-server    - Compila e executa o servidor"
	@echo "  make clean         - Remove executáveis e logs"
	@echo "  make distclean     - Remove tudo (incluindo go.mod/go.sum)"
	@echo "  make help          - Mostra esta ajuda"
	@echo ""
	@echo "Para executar o cliente:"
	@echo "  ./run_client.sh <nome_jogador> [servidor] [mapa]"
	@echo ""
	@echo "Exemplos:"
	@echo "  Terminal 1: make run-server"
	@echo "  Terminal 2: ./run_client.sh Alice"
	@echo "  Terminal 3: ./run_client.sh Bob"
	@echo ""
