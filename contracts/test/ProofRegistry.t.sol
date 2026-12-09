// SPDX-License-Identifier: MIT
pragma solidity 0.8.28;

import {Test} from "forge-std/Test.sol";
import {ProofRegistry} from "../src/ProofRegistry.sol";

contract ProofRegistryTest is Test {
    event ProofRegistered(bytes32 indexed hash, address indexed registrar, uint256 timestamp);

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

    function testFuzz_RegistraQualquerHashNaoVazio(bytes32 h) public {
        vm.assume(h != bytes32(0));
        vm.prank(owner);
        registry.register(h);
        assertTrue(registry.exists(h));
    }
}
