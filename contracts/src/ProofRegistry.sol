// SPDX-License-Identifier: MIT
pragma solidity 0.8.28;

/// @title ProofRegistry
/// @notice Registro imutável de hashes SHA-256 de eventos logísticos do TrackNode.
/// @dev Guarda apenas o hash (nunca dados de negócio ou pessoais). Cada hash é
///      registrado uma única vez e nunca é sobrescrito nem removido.
contract ProofRegistry {
    /// @notice Conta autorizada a registrar provas (a chave do back-end).
    address public immutable owner;

    /// @dev timestamp do bloco do registro; 0 significa "não registrado".
    mapping(bytes32 => uint256) private _registeredAt;

    event ProofRegistered(bytes32 indexed hash, address indexed registrar, uint256 timestamp);

    error NotOwner();
    error ZeroOwner();
    error EmptyHash();
    error AlreadyRegistered(bytes32 hash);

    constructor(address owner_) {
        if (owner_ == address(0)) revert ZeroOwner();
        owner = owner_;
    }

    /// @notice Registra o hash de uma prova. Reverte se já existir.
    function register(bytes32 hash) external {
        if (msg.sender != owner) revert NotOwner();
        if (hash == bytes32(0)) revert EmptyHash();
        if (_registeredAt[hash] != 0) revert AlreadyRegistered(hash);

        _registeredAt[hash] = block.timestamp;
        emit ProofRegistered(hash, msg.sender, block.timestamp);
    }

    /// @notice Diz se o hash foi registrado.
    function exists(bytes32 hash) external view returns (bool) {
        return _registeredAt[hash] != 0;
    }

    /// @notice Timestamp do bloco em que o hash foi registrado (0 se não registrado).
    function registeredAt(bytes32 hash) external view returns (uint256) {
        return _registeredAt[hash];
    }
}
