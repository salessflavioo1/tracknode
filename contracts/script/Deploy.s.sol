// SPDX-License-Identifier: MIT
pragma solidity 0.8.28;

import {Script, console} from "forge-std/Script.sol";
import {ProofRegistry} from "../src/ProofRegistry.sol";

/// Uso (anvil local):
///   OWNER_ADDRESS=0x... forge script script/Deploy.s.sol --rpc-url $ETH_RPC_URL --private-key $DEPLOYER_KEY --broadcast
/// A chave e o RPC vêm do ambiente; nunca são gravados no repositório.
contract Deploy is Script {
    function run() external returns (ProofRegistry registry) {
        address owner = vm.envAddress("OWNER_ADDRESS");
        vm.startBroadcast();
        registry = new ProofRegistry(owner);
        vm.stopBroadcast();
        console.log("ProofRegistry:", address(registry));
    }
}
