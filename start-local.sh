#!/bin/bash
# Script para iniciar todos os serviços lorebase localmente
# Uso: ./start-local.sh

set -e

echo "🚀 lorebase - Local Development Startup"
echo "======================================="
echo ""

# Configurar credenciais AWS para SAM CLI
export AWS_ACCESS_KEY_ID=AKIAIOSFODNN7EXAMPLE
export AWS_SECRET_ACCESS_KEY=wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY
export AWS_DEFAULT_REGION=us-east-1
export AWS_REGION=us-east-1
export SAM_CLI_TELEMETRY=0

echo "✅ Credenciais AWS configuradas"
echo ""

# Diretório base
BASE_DIR="$(cd "$(dirname "$0")" && pwd)"
cd "$BASE_DIR"

echo "📁 Diretório: $BASE_DIR"
echo ""

# Função para parar serviços anteriores
cleanup() {
    echo ""
    echo "🛑 Parando serviços..."
    pkill -f "sam local start-api" 2>/dev/null || true
    sleep 2
    echo "✅ Serviços parados"
}

trap cleanup EXIT

# Verificar se os env.json existem
echo "🔍 Verificando configurações..."
for service in series-catalog user-tracking recommendation experience-bff; do
    if [ ! -f "$service/env.json" ]; then
        echo "❌ Arquivo $service/env.json não encontrado!"
        echo "   Copie de env.json.example e configure as variáveis"
        exit 1
    fi
    echo "   ✅ $service/env.json"
done
echo ""

# Compilar todos os serviços
echo "🔨 Compilando serviços..."
for service in series-catalog user-tracking recommendation experience-bff; do
    echo "   Compilando $service..."
    cd "$BASE_DIR/$service"
    GOOS=linux GOARCH=amd64 go build -o bin/bootstrap ./cmd/api 2>&1 | grep -v "^go: " || true
    chmod +x bin/bootstrap
    echo "   ✅ $service compilado"
done
echo ""

# Iniciar serviços em terminais separados
echo "🚀 Iniciando serviços SAM Local..."
echo ""
echo "📌 NOTA: Cada serviço será iniciado em um terminal separado"
echo ""

# Verificar qual terminal está disponível
if command -v gnome-terminal &> /dev/null; then
    TERMINAL="gnome-terminal"
elif command -v konsole &> /dev/null; then
    TERMINAL="konsole"
elif command -v xterm &> /dev/null; then
    TERMINAL="xterm"
elif command -v alacritty &> /dev/null; then
    TERMINAL="alacritty"
else
    echo "⚠️  Nenhum terminal gráfico encontrado"
    echo "📝 Comandos para executar manualmente em terminais separados:"
    echo ""
    echo "Terminal 1 - Series Catalog (porta 3000):"
    echo "  cd $BASE_DIR/series-catalog && sam local start-api --env-vars env.json --port 3000"
    echo ""
    echo "Terminal 2 - User Tracking (porta 3001):"
    echo "  cd $BASE_DIR/user-tracking && sam local start-api --env-vars env.json --port 3001"
    echo ""
    echo "Terminal 3 - Recommendation (porta 3002):"
    echo "  cd $BASE_DIR/recommendation && sam local start-api --env-vars env.json --port 3002"
    echo ""
    echo "Terminal 4 - Experience BFF (porta 3003):"
    echo "  cd $BASE_DIR/experience-bff && sam local start-api --env-vars env.json --port 3003"
    echo ""
    exit 0
fi

echo "🖥️  Usando terminal: $TERMINAL"
echo ""

# Iniciar series-catalog
echo "1️⃣  Iniciando Series Catalog na porta 3000..."
$TERMINAL -- bash -c "
    cd '$BASE_DIR/series-catalog'
    echo '📺 Series Catalog - Porta 3000'
    echo '===================='
    sam local start-api --env-vars env.json --port 3000
    read -p 'Pressione Enter para fechar...'
" 2>/dev/null &
sleep 3

# Iniciar user-tracking
echo "2️⃣  Iniciando User Tracking na porta 3001..."
$TERMINAL -- bash -c "
    cd '$BASE_DIR/user-tracking'
    echo '📊 User Tracking - Porta 3001'
    echo '===================='
    sam local start-api --env-vars env.json --port 3001
    read -p 'Pressione Enter para fechar...'
" 2>/dev/null &
sleep 3

# Iniciar recommendation
echo "3️⃣  Iniciando Recommendation na porta 3002..."
$TERMINAL -- bash -c "
    cd '$BASE_DIR/recommendation'
    echo '🎯 Recommendation - Porta 3002'
    echo '===================='
    sam local start-api --env-vars env.json --port 3002
    read -p 'Pressione Enter para fechar...'
" 2>/dev/null &
sleep 3

# Iniciar experience-bff
echo "4️⃣  Iniciando Experience BFF na porta 3003..."
$TERMINAL -- bash -c "
    cd '$BASE_DIR/experience-bff'
    echo '🚀 Experience BFF - Porta 3003'
    echo '===================='
    echo '📚 Endpoints disponíveis:'
    echo '  GET  /dashboard'
    echo '  GET  /series?q=query'
    echo '  GET  /series/{id}'
    echo '  GET  /tracking?status=status'
    echo '  POST /tracking'
    echo '  PUT  /tracking/{id}'
    echo '  DELETE /tracking/{id}'
    echo '  GET  /recommendation/next'
    echo ''
    sam local start-api --env-vars env.json --port 3003
    read -p 'Pressione Enter para fechar...'
" 2>/dev/null &

echo ""
echo "✅ Todos os serviços iniciados!"
echo ""
echo "📊 Resumo das Portas:"
echo "  📺 Series Catalog:   http://localhost:3000"
echo "  📊 User Tracking:    http://localhost:3001"
echo "  🎯 Recommendation:   http://localhost:3002"
echo "  🚀 Experience BFF:   http://localhost:3003"
echo ""
echo "🧪 Testar a API:"
echo "  curl http://localhost:3003/dashboard -H \"x-user-id: test-user\""
echo ""
echo "⚠️  Para parar todos os serviços, feche os terminais ou execute:"
echo "  pkill -f 'sam local start-api'"
echo ""
echo "Pressione Ctrl+C para parar este script (os serviços continuarão rodando)"
echo ""

# Manter script rodando
while true; do
    sleep 1
done
