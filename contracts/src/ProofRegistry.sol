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

    /// @dev a primeira prova registrada que apontou para este hash como a anterior; zero = nenhuma. Guardar o hash (e
    ///      não só "tem sucessora") deixa a verificação notar o último evento apagado mesmo depois de um evento novo
    ///      apontar de novo para o mesmo anterior (decisão sucessora-no-proofregistry).
    mapping(bytes32 => bytes32) private _successor;

    event ProofRegistered(bytes32 indexed hash, address indexed registrar, uint256 timestamp);
    event ProofLinked(bytes32 indexed hash, bytes32 indexed prev);

    error NotOwner();
    error ZeroOwner();
    error EmptyHash();
    error AlreadyRegistered(bytes32 hash);
    error SelfLink();

    constructor(address owner_) {
        if (owner_ == address(0)) revert ZeroOwner();
        owner = owner_;
    }

    /// @notice Registra o hash de uma prova. Reverte se já existir.
    function register(bytes32 hash) external {
        _register(hash);
    }

    /// @notice Registra o hash de uma prova e anota [hash] como a sucessora de [prev], a prova anterior do mesmo
    ///         produto. prev zero = primeira prova da corrente (só registra). Reverte se o hash já existir.
    /// @dev prev é só um hash (nunca dado de negócio) e pode ter sido registrado noutro contrato ou nem ter
    ///      sido registrado ainda. A primeira sucessora anotada não é sobrescrita: uma segunda prova apontando
    ///      para o mesmo anterior é um galho, que a verificação acusa.
    function registerLinked(bytes32 hash, bytes32 prev) external {
        if (hash == prev) revert SelfLink();
        _register(hash);
        if (prev != bytes32(0)) {
            if (_successor[prev] == bytes32(0)) _successor[prev] = hash;
            emit ProofLinked(hash, prev);
        }
    }

    /// @notice A primeira prova registrada que apontou para [hash] como a anterior (zero = nenhuma).
    function successorOf(bytes32 hash) external view returns (bytes32) {
        return _successor[hash];
    }

    function _register(bytes32 hash) private {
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
