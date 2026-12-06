.PHONY: contracts-test bindings backend-test db-up db-down sqlc frontend-test mobile-test mobile-build test

contracts-test:
	cd contracts && forge test

# Gera o binding Go do ProofRegistry a partir do ABI/bytecode compilados pelo Foundry.
bindings:
	cd contracts && forge build
	mkdir -p backend/internal/platform/ethereum/proofregistry
	python3 -c "import json;j=json.load(open('contracts/out/ProofRegistry.sol/ProofRegistry.json'));open('contracts/out/ProofRegistry.abi.json','w').write(json.dumps(j['abi']));open('contracts/out/ProofRegistry.bin','w').write(j['bytecode']['object'])"
	abigen --abi contracts/out/ProofRegistry.abi.json --bin contracts/out/ProofRegistry.bin --pkg proofregistry --type ProofRegistry --out backend/internal/platform/ethereum/proofregistry/proofregistry.go

backend-test:
	cd backend && go vet ./... && go test -race -count=1 ./...

# Bancos descartáveis para os testes de integração dos repositories
db-up:
	docker compose -f docker-compose.test.yml up -d --wait

db-down:
	docker compose -f docker-compose.test.yml down -v

sqlc:
	cd backend && sqlc generate

frontend-test:
	cd frontend && pnpm typecheck && pnpm test && pnpm build

# Testes de JVM do app Android (não exigem aparelho nem emulador).
mobile-test:
	cd mobile && ./gradlew :app:testDebugUnitTest

mobile-build:
	cd mobile && ./gradlew :app:assembleDebug

# Tudo o que roda sem aparelho. Exige "make db-up" para os repositories nos quatro bancos.
test: contracts-test backend-test frontend-test mobile-test
