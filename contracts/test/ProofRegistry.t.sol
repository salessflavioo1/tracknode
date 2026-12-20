// SPDX-License-Identifier: MIT
pragma solidity 0.8.28;

import {Test} from "forge-std/Test.sol";
import {ProofRegistry} from "../src/ProofRegistry.sol";

contract ProofRegistryTest is Test {
    event ProofRegistered(bytes32 indexed hash, address indexed registrar, uint256 timestamp);
    event ProofLinked(bytes32 indexed hash, bytes32 indexed prev);

    ProofRegistry internal registry;
    address internal owner = makeAddr("owner");
    address internal stranger = makeAddr("stranger");
    bytes32 internal constant H = keccak256("evento-1");

    function setUp() public {
        registry = new ProofRegistry(owner);
    }

    function test_RegistraEConsulta() public {
        vm.warp(1_800_000_000);
        vm.prank(owner);
        registry.register(H);

        assertTrue(registry.exists(H));
        assertEq(registry.registeredAt(H), 1_800_000_000);
    }

    function test_HashNaoRegistradoNaoExiste() public view {
        assertFalse(registry.exists(H));
        assertEq(registry.registeredAt(H), 0);
    }

    function test_EmiteEvento() public {
        vm.warp(1_800_000_000);
        vm.expectEmit(true, true, false, true);
        emit ProofRegistered(H, owner, 1_800_000_000);
        vm.prank(owner);
        registry.register(H);
    }

    function test_NaoSobrescreveHashJaRegistrado() public {
        vm.warp(1_800_000_000);
        vm.prank(owner);
        registry.register(H);

        vm.warp(1_900_000_000);
        vm.prank(owner);
        vm.expectRevert(abi.encodeWithSelector(ProofRegistry.AlreadyRegistered.selector, H));
        registry.register(H);

        assertEq(registry.registeredAt(H), 1_800_000_000);
    }

    function test_SomenteOwnerRegistra() public {
        vm.prank(stranger);
        vm.expectRevert(ProofRegistry.NotOwner.selector);
        registry.register(H);
        assertFalse(registry.exists(H));
    }

    function test_RejeitaOwnerZero() public {
        vm.expectRevert(ProofRegistry.ZeroOwner.selector);
        new ProofRegistry(address(0));
    }

    function test_RejeitaHashVazio() public {
        vm.prank(owner);
        vm.expectRevert(ProofRegistry.EmptyHash.selector);
        registry.register(bytes32(0));
    }

    // decisão sucessora-no-proofregistry: registrar com o elo marca a prova anterior, e é assim que se nota o último evento apagado.
    function test_RegistroEncadeadoMarcaAAnterior() public {
        bytes32 h2 = keccak256("evento-2");
        vm.warp(1_800_000_000);
        vm.startPrank(owner);
        registry.registerLinked(H, bytes32(0));
        assertEq(registry.successorOf(H), bytes32(0), "a primeira prova ainda nao tem sucessora");

        vm.expectEmit(true, true, false, false);
        emit ProofLinked(h2, H);
        registry.registerLinked(h2, H);

        assertTrue(registry.exists(h2));
        assertEq(registry.registeredAt(h2), 1_800_000_000);
        assertEq(registry.successorOf(H), h2);
        assertEq(registry.successorOf(h2), bytes32(0));

        // Galho: outra prova apontando para o mesmo anterior registra, mas a primeira sucessora fica.
        bytes32 h3 = keccak256("evento-3");
        registry.registerLinked(h3, H);
        vm.stopPrank();
        assertTrue(registry.exists(h3));
        assertEq(registry.successorOf(H), h2, "a primeira sucessora nao e sobrescrita");
    }

    function test_RegistroEncadeadoSoDoOwnerSemRepetirNemApontarPraSi() public {
        vm.prank(stranger);
        vm.expectRevert(ProofRegistry.NotOwner.selector);
        registry.registerLinked(H, keccak256("anterior"));
        assertEq(registry.successorOf(keccak256("anterior")), bytes32(0), "recusa nao marca o anterior");

        vm.startPrank(owner);
        vm.expectRevert(ProofRegistry.SelfLink.selector);
        registry.registerLinked(H, H);
        vm.expectRevert(ProofRegistry.EmptyHash.selector);
        registry.registerLinked(bytes32(0), H);
        assertEq(registry.successorOf(H), bytes32(0));

        registry.registerLinked(H, bytes32(0));
        vm.expectRevert(abi.encodeWithSelector(ProofRegistry.AlreadyRegistered.selector, H));
        registry.registerLinked(H, keccak256("outro"));
        vm.stopPrank();
        assertEq(registry.successorOf(keccak256("outro")), bytes32(0), "registro repetido nao marca nada");
    }

    function testFuzz_RegistraQualquerHashNaoVazio(bytes32 h) public {
        vm.assume(h != bytes32(0));
        vm.prank(owner);
        registry.register(h);
        assertTrue(registry.exists(h));
    }
}
