.PHONY: dev api forge-std contracts-test bindings backend-test db-up db-down sqlc frontend-test mobile-test mobile-build mobile-release test

# Ambiente local completo: PostgreSQL descartável (o mesmo dos testes, dados em memória: somem no
# "make db-down"), API em :8080 com backend/.env e a página pública em http://localhost:5173.
# Ctrl+C derruba a API e o Vite; o banco fica no ar até "make db-down".
dev: db-up
	@test -f backend/.env || { echo "Falta backend/.env: copie backend/.env.example e preencha AUTH_JWT_SECRET e ADMIN_*"; exit 1; }
	cd frontend && pnpm install --frozen-lockfile
	trap 'kill 0' INT TERM EXIT; $(MAKE) api & (cd frontend && pnpm dev) & wait

# Só a API, com as variáveis de backend/.env (o Go não lê o arquivo sozinho).
api:
	@test -f backend/.env || { echo "Falta backend/.env: copie backend/.env.example"; exit 1; }
	cd backend && set -a && . ./.env && set +a && go run ./cmd/api

# A forge-std é um submódulo fixado num commit (contracts/lib/forge-std); baixa na primeira vez.
forge-std:
	git submodule update --init --depth 1 contracts/lib/forge-std

contracts-test: forge-std
	cd contracts && forge test

# Gera o binding Go do ProofRegistry a partir do ABI/bytecode compilados pelo Foundry.
bindings: forge-std
	cd contracts && forge build
	mkdir -p backend/internal/platform/ethereum/proofregistry
	node -e "const fs=require('fs');const j=JSON.parse(fs.readFileSync('contracts/out/ProofRegistry.sol/ProofRegistry.json'));fs.writeFileSync('contracts/out/ProofRegistry.abi.json',JSON.stringify(j.abi));fs.writeFileSync('contracts/out/ProofRegistry.bin',j.bytecode.object)"
	abigen --abi contracts/out/ProofRegistry.abi.json --bin contracts/out/ProofRegistry.bin --pkg proofregistry --type ProofRegistry --out backend/internal/platform/ethereum/proofregistry/proofregistry.go

# Testes de integração: só PostgreSQL por padrão (decisão testes-so-postgresql). TEST_DB_TODOS=1 (no ambiente ou
# "make db-up backend-test TEST_DB_TODOS=1") inclui MySQL 8.0, MySQL 8.4 e MariaDB 11.8.
export TEST_DB_TODOS
PERFIL_DB = $(if $(filter 1,$(TEST_DB_TODOS)),--profile todos,)

# Exige "make db-up": sem o banco, falha em vez de pular os testes de integração (TEST_DB_OBRIGATORIO).
backend-test:
	cd backend && go vet ./... && TEST_DB_OBRIGATORIO=1 go test -race -count=1 ./...

# Bancos descartáveis para os testes de integração dos repositories
db-up:
	docker compose -f docker-compose.test.yml $(PERFIL_DB) up -d --wait

# Derruba também os do perfil "todos", se tiverem sido ligados.
db-down:
	docker compose -f docker-compose.test.yml --profile todos down -v

# Gera o código do sqlc e deriva cada repository_mysql.go do repository_pg.go (decisão repositories-mysql-derivados).
sqlc:
	cd backend && sqlc generate && bash scripts/derive-mysql-repos.sh

frontend-test:
	cd frontend && pnpm typecheck && pnpm test && pnpm build

# SDK do Android: o ANDROID_HOME do ambiente ou, sem ele (shell sem o mise ativado), o do mise.toml.
SDK_ANDROID = $(or $(ANDROID_HOME),$(shell mise where android-sdk 2>/dev/null))
GRADLEW = $(if $(SDK_ANDROID),ANDROID_HOME="$(SDK_ANDROID)") ./gradlew

# Testes de JVM do app Android (não exigem aparelho nem emulador).
mobile-test:
	cd mobile && $(GRADLEW) :app:testDebugUnitTest

mobile-build:
	cd mobile && $(GRADLEW) :app:assembleDebug

# APK de release do ambiente descrito em TRACKNODE_* (URL, domínio do QR e assinatura; mobile/README.md).
mobile-release:
	@test -n "$$TRACKNODE_API_URL" -a -n "$$TRACKNODE_QR_HOST" -a -n "$$TRACKNODE_KEYSTORE" || { echo "Defina TRACKNODE_API_URL, TRACKNODE_QR_HOST e TRACKNODE_KEYSTORE* (mobile/README.md)"; exit 1; }
	cd mobile && $(GRADLEW) :app:assembleRelease -Ptracknode.apiBaseUrl.release="$$TRACKNODE_API_URL" -PappLinkHost="$$TRACKNODE_QR_HOST"

# Tudo o que roda sem aparelho. Exige "make db-up" para os repositories (PostgreSQL; com
# TEST_DB_TODOS=1, os quatro bancos).
test: contracts-test backend-test frontend-test mobile-test
