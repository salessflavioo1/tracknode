// SPDX-License-Identifier: MIT
pragma solidity 0.8.28;

import {Test, Vm} from "forge-std/Test.sol";
import {StdInvariant} from "forge-std/StdInvariant.sol";
import {ProofRegistry} from "../src/ProofRegistry.sol";
import {Deploy} from "../script/Deploy.s.sol";

/// Testes de CONTRATO do ProofRegistry: conferem o que o AGENTS.md e os clientes (adaptador Go via abigen,
/// página pública, reenviador) assumem do contrato, além do comportamento básico de ProofRegistry.t.sol.
/// Os valores literais (seletores e topic0) são propositais: se mudarem, o binding Go e quem lê o evento quebram.
contract ProofRegistryContratoTest is Test {
    ProofRegistry internal registry;
    address internal owner = makeAddr("owner");
    address internal stranger = makeAddr("stranger");
    bytes32 internal constant H = keccak256("evento-1");
    bytes32 internal constant H2 = keccak256("evento-2");

    function setUp() public {
        registry = new ProofRegistry(owner);
    }

    // ---------------------------------------------------------------- superfície do ABI (o binding Go depende dela)

    function test_SeletoresFixos() public view {
        assertEq(ProofRegistry.register.selector, bytes4(0xe1fa8e84));
        assertEq(ProofRegistry.exists.selector, bytes4(0x38a699a4));
        assertEq(ProofRegistry.registeredAt.selector, bytes4(0x3dd8a007));
        assertEq(registry.owner.selector, bytes4(0x8da5cb5b));
        // e batem com a assinatura em texto (o que o abigen usa)
        assertEq(ProofRegistry.register.selector, bytes4(keccak256("register(bytes32)")));
        assertEq(ProofRegistry.exists.selector, bytes4(keccak256("exists(bytes32)")));
        assertEq(ProofRegistry.registeredAt.selector, bytes4(keccak256("registeredAt(bytes32)")));
        assertEq(registry.owner.selector, bytes4(keccak256("owner()")));
        // registro encadeado (decisão sucessora-no-proofregistry)
        assertEq(ProofRegistry.registerLinked.selector, bytes4(0x048fa5a0));
        assertEq(ProofRegistry.successorOf.selector, bytes4(0xaaa8ab21));
        assertEq(ProofRegistry.registerLinked.selector, bytes4(keccak256("registerLinked(bytes32,bytes32)")));
        assertEq(ProofRegistry.successorOf.selector, bytes4(keccak256("successorOf(bytes32)")));
    }

    function test_Topic0DoEventoEhFixo() public pure {
        bytes32 topic0 = keccak256("ProofRegistered(bytes32,address,uint256)");
        assertEq(topic0, 0x6979dae16feac53541a63b91de904f762731ce0f18bdbc8d6a6b7b1a506bed14);
        assertEq(keccak256("ProofLinked(bytes32,bytes32)"), 0x73de424a4ffd1107e03ff6aceafd3c98758863b16f4b79006752eb510d7498ae);
    }

    /// "Imutável": não existe nenhuma função para remover, substituir, transferir a posse ou receber ETH.
    function test_NaoExisteFuncaoDeAlterarOuRemover() public {
        string[8] memory sigs = [
            "unregister(bytes32)",
            "remove(bytes32)",
            "revoke(bytes32)",
            "update(bytes32)",
            "overwrite(bytes32,uint256)",
            "transferOwnership(address)",
            "setOwner(address)",
            "renounceOwnership()"
        ];
        for (uint256 i = 0; i < sigs.length; i++) {
            (bool ok,) = address(registry).call(abi.encodeWithSignature(sigs[i], H));
            assertFalse(ok, sigs[i]);
        }
    }

    function test_NaoAceitaEthNemChamadaVazia() public {
        vm.deal(owner, 1 ether);
        vm.prank(owner);
        (bool okEth,) = address(registry).call{value: 1}("");
        assertFalse(okEth, "receive/fallback inesperado");
        (bool okEmpty,) = address(registry).call("");
        assertFalse(okEmpty, "fallback inesperado");
        assertEq(address(registry).balance, 0);
    }

    function test_RegisterNaoEhPayable() public {
        vm.deal(owner, 1 ether);
        vm.prank(owner);
        (bool ok,) = address(registry).call{value: 1}(abi.encodeCall(ProofRegistry.register, (H)));
        assertFalse(ok);
        assertFalse(registry.exists(H));
    }

    // ---------------------------------------------------------------- evento Solidity (lido por quem audita a rede)

    function test_RegistroEmiteExatamenteUmLogComTopicsEDados() public {
        vm.warp(1_800_000_000);
        vm.recordLogs();
        vm.prank(owner);
        registry.register(H);

        Vm.Log[] memory logs = vm.getRecordedLogs();
        assertEq(logs.length, 1, "um registro, um log");
        assertEq(logs[0].emitter, address(registry));
        assertEq(logs[0].topics.length, 3, "topic0 + hash + registrar (indexados)");
        assertEq(logs[0].topics[0], keccak256("ProofRegistered(bytes32,address,uint256)"));
        assertEq(logs[0].topics[1], H);
        assertEq(logs[0].topics[2], bytes32(uint256(uint160(owner))));
        assertEq(abi.decode(logs[0].data, (uint256)), 1_800_000_000, "timestamp vai nos dados, nao nos topics");
    }

    function test_RegistroRecusadoNaoEmiteLogNemAlteraEstado() public {
        vm.prank(owner);
        registry.register(H);
        vm.recordLogs();

        vm.prank(owner);
        vm.expectRevert(abi.encodeWithSelector(ProofRegistry.AlreadyRegistered.selector, H));
        registry.register(H);
        vm.prank(stranger);
        vm.expectRevert(ProofRegistry.NotOwner.selector);
        registry.register(H2);

        assertEq(vm.getRecordedLogs().length, 0);
        assertFalse(registry.exists(H2));
    }

    // ---------------------------------------------------------------- regras de acesso e ordem das validações

    function test_NaoDonoRecebeNotOwnerAntesDeQualquerOutraValidacao() public {
        vm.prank(owner);
        registry.register(H);

        vm.startPrank(stranger);
        vm.expectRevert(ProofRegistry.NotOwner.selector);
        registry.register(bytes32(0)); // hash vazio, mas quem chama não é o dono
        vm.expectRevert(ProofRegistry.NotOwner.selector);
        registry.register(H); // já registrado, mas quem chama não é o dono
        vm.stopPrank();
    }

    function test_ContratoDeployadorNaoEhDonoPorPadrao() public {
        // quem faz o deploy (este teste) não ganha poder algum: só o owner_ informado registra
        vm.expectRevert(ProofRegistry.NotOwner.selector);
        registry.register(H);
    }

    function test_DonoEhImutavelEIgualAoDoConstrutor() public {
        assertEq(registry.owner(), owner);
        vm.prank(owner);
        registry.register(H);
        assertEq(registry.owner(), owner);
    }

    function testFuzz_QualquerOutroEnderecoNaoRegistra(address caller, bytes32 h) public {
        vm.assume(caller != owner);
        vm.prank(caller);
        vm.expectRevert(ProofRegistry.NotOwner.selector);
        registry.register(h);
        assertFalse(registry.exists(h));
    }

    function testFuzz_QualquerDonoNaoZeroEhAceitoEPodeRegistrar(address newOwner, bytes32 h) public {
        vm.assume(newOwner != address(0) && h != bytes32(0));
        ProofRegistry r = new ProofRegistry(newOwner);
        assertEq(r.owner(), newOwner);
        vm.prank(newOwner);
        r.register(h);
        assertTrue(r.exists(h));
    }

    // ---------------------------------------------------------------- consulta e independência entre hashes

    function test_HashVazioNuncaExiste() public {
        assertFalse(registry.exists(bytes32(0)));
        assertEq(registry.registeredAt(bytes32(0)), 0);
        vm.prank(owner);
        vm.expectRevert(ProofRegistry.EmptyHash.selector);
        registry.register(bytes32(0));
        assertFalse(registry.exists(bytes32(0)));
    }

    function test_HashesSaoIndependentes() public {
        vm.warp(1_800_000_000);
        vm.prank(owner);
        registry.register(H);
        assertFalse(registry.exists(H2), "registrar um hash nao registra outro");

        vm.warp(1_800_000_500);
        vm.prank(owner);
        registry.register(H2);

        assertEq(registry.registeredAt(H), 1_800_000_000);
        assertEq(registry.registeredAt(H2), 1_800_000_500);
    }

    function test_TimestampEhODoBlocoDoRegistro() public {
        vm.warp(1_800_000_000);
        vm.roll(100);
        vm.prank(owner);
        registry.register(H);
        vm.warp(1_900_000_000);
        vm.roll(200);
        assertEq(registry.registeredAt(H), 1_800_000_000, "consultar depois nao muda o timestamp");
    }

    function test_ConsultaNaoEscreveNemCustaEstado() public {
        // exists e registeredAt são view: chamadas por staticcall funcionam
        (bool ok1,) = address(registry).staticcall(abi.encodeCall(ProofRegistry.exists, (H)));
        (bool ok2,) = address(registry).staticcall(abi.encodeCall(ProofRegistry.registeredAt, (H)));
        (bool ok3,) = address(registry).staticcall(abi.encodeWithSignature("owner()"));
        assertTrue(ok1 && ok2 && ok3);
        // register não é view: staticcall tem de falhar
        vm.prank(owner);
        (bool ok4,) = address(registry).staticcall{gas: 200_000}(abi.encodeCall(ProofRegistry.register, (H)));
        assertFalse(ok4);
    }

    function test_VariosRegistrosNoMesmoBlocoSaoPermitidos() public {
        vm.warp(1_800_000_000);
        vm.startPrank(owner);
        for (uint256 i = 1; i <= 20; i++) {
            registry.register(keccak256(abi.encode(i)));
        }
        vm.stopPrank();
        for (uint256 i = 1; i <= 20; i++) {
            assertEq(registry.registeredAt(keccak256(abi.encode(i))), 1_800_000_000);
        }
    }

    // ---------------------------------------------------------------- custo (o reenviador paga gás por prova)

    function test_CustoDoRegistroFicaNoOrcamento() public {
        vm.prank(owner);
        uint256 before = gasleft();
        registry.register(H);
        uint256 used = before - gasleft();
        // Medido: ~51k (1 SSTORE novo de 22,1k + log com 2 topics + acessos frios). Teto de 65k com folga;
        // estourar indica armazenamento extra por prova (o contrato deve guardar só o hash e o timestamp).
        assertLt(used, 65_000, "register ficou mais caro que o orcamento");
    }

    // ---------------------------------------------------------------- script de deploy (ambiente, nunca valor padrão)

    // Um teste só, em sequência: vm.setEnv muda o ambiente do processo inteiro e o forge roda os testes em
    // paralelo, então três testes com OWNER_ADDRESS diferentes liam o valor um do outro (falha intermitente).
    function test_DeployLeOwnerDoAmbiente() public {
        Deploy d = new Deploy();

        vm.setEnv("OWNER_ADDRESS", vm.toString(owner));
        ProofRegistry r = d.run();
        assertEq(r.owner(), owner);
        assertTrue(address(r).code.length > 0);

        // Sem valor padrão: ausente, o script aborta (AGENTS.md: "nada que aponte para produção tem padrão").
        vm.setEnv("OWNER_ADDRESS", "");
        vm.expectRevert();
        d.run();

        // Owner zero é recusado pelo próprio contrato. Fica por último: a reversão acontece com o broadcast
        // já aberto pelo script.
        vm.setEnv("OWNER_ADDRESS", "0x0000000000000000000000000000000000000000");
        vm.expectRevert(ProofRegistry.ZeroOwner.selector);
        d.run();
    }
}

/// Chama o contrato com sequências arbitrárias, de dono e de estranhos, e guarda o que foi aceito.
contract RegistryHandler is Test {
    ProofRegistry public immutable registry;
    address public immutable owner;
    bytes32[] public accepted;
    mapping(bytes32 => uint256) public firstTimestamp;

    constructor(ProofRegistry r, address o) {
        registry = r;
        owner = o;
    }

    function register(bytes32 h, bool asOwner, uint32 warpBy) public {
        vm.warp(block.timestamp + warpBy);
        vm.prank(asOwner ? owner : address(0xBAD));
        try registry.register(h) {
            // aceito: só pode acontecer pelo dono, hash não vazio e nunca visto antes
            require(asOwner && h != bytes32(0) && firstTimestamp[h] == 0, "registro indevido aceito");
            firstTimestamp[h] = block.timestamp;
            accepted.push(h);
        } catch {}
    }

    function acceptedLength() external view returns (uint256) {
        return accepted.length;
    }
}

/// forge-config: default.invariant.runs = 24
/// forge-config: default.invariant.depth = 60
contract ProofRegistryInvarianteTest is StdInvariant, Test {
    ProofRegistry internal registry;
    RegistryHandler internal handler;
    address internal owner = makeAddr("owner");

    function setUp() public {
        vm.warp(1_800_000_000);
        registry = new ProofRegistry(owner);
        handler = new RegistryHandler(registry, owner);
        targetContract(address(handler));
    }

    /// Imutabilidade: todo hash aceito continua registrado, com o MESMO timestamp do primeiro registro.
    function invariant_RegistroNuncaMudaNemSome() public view {
        uint256 n = handler.acceptedLength();
        for (uint256 i = 0; i < n; i++) {
            bytes32 h = handler.accepted(i);
            assertTrue(registry.exists(h));
            assertEq(registry.registeredAt(h), handler.firstTimestamp(h));
        }
    }

    function invariant_DonoNuncaMuda() public view {
        assertEq(registry.owner(), owner);
    }
}
