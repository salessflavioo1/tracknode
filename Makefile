.PHONY: contracts-test bindings backend-test db-up db-down sqlc frontend-test mobile-test mobile-build test

contracts-test:
	cd contracts && forge test

# Gera o binding Go do ProofRegistry a partir do ABI/bytecode compilados pelo Foundry.
bindings:
	cd contracts && forge build
	mkdir -p backend/internal/platform/ethereum/proofregistry
	python3 -c "import json;j=json.load(open('contracts/out/ProofRegistry.sol/ProofRegistry.json'));open('contracts/out/ProofRegistry.abi.json','w').write(json.dumps(j['abi']));open('contracts/out/ProofRegistry.bin','w').write(j['bytecode']['object'])"
	abigen --abi contracts/out/ProofRegistry.abi.json --bin contracts/out/ProofRegistry.bin --pkg proofregistry --type ProofRegistry --out backend/internal/platform/ethereum/proofregistry/proofregistry.go

# Testes de integração: só PostgreSQL por padrão (ADR 0013). TEST_DB_TODOS=1 (no ambiente ou
# "make db-up backend-test TEST_DB_TODOS=1") inclui MySQL 8.0, MySQL 8.4 e MariaDB 11.8.
export TEST_DB_TODOS
PERFIL_DB = $(if $(filter 1,$(TEST_DB_TODOS)),--profile todos,)

backend-test:
	cd backend && go vet ./... && go test -race -count=1 ./...

# Bancos descartáveis para os testes de integração dos repositories
db-up:
	docker compose -f docker-compose.test.yml $(PERFIL_DB) up -d --wait

# Derruba também os do perfil "todos", se tiverem sido ligados.
db-down:
	docker compose -f docker-compose.test.yml --profile todos down -v

sqlc:
	cd backend && sqlc generate

frontend-test:
	cd frontend && pnpm typecheck && pnpm test && pnpm build

# Testes de JVM do app Android (não exigem aparelho nem emulador).
mobile-test:
	cd mobile && ./gradlew :app:testDebugUnitTest

mobile-build:
	cd mobile && ./gradlew :app:assembleDebug

# Tudo o que roda sem aparelho. Exige "make db-up" para os repositories (PostgreSQL; com
# TEST_DB_TODOS=1, os quatro bancos).
test: contracts-test backend-test frontend-test mobile-test
