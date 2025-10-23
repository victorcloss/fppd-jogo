#!/bin/bash
# Script para executar o cliente do jogo multiplayer

if [ -z "$1" ]; then
    echo "Uso: ./run_client.sh <nome_do_jogador> [servidor] [mapa]"
    echo ""
    echo "Exemplos:"
    echo "  ./run_client.sh Alice"
    echo "  ./run_client.sh Bob localhost:8080"
    echo "  ./run_client.sh Carol localhost:8080 mapa_teste.txt"
    echo ""
    exit 1
fi

NOME=$1
SERVIDOR=${2:-localhost:8080}
MAPA=${3:-mapa.txt}

echo "=========================================="
echo "  CLIENTE - JOGO MULTIPLAYER"
echo "=========================================="
echo "Jogador: $NOME"
echo "Servidor: $SERVIDOR"
echo "Mapa: $MAPA"
echo ""
echo "Conectando ao servidor..."
echo ""

./cliente -nome "$NOME" -server "$SERVIDOR" -mapa "$MAPA"
