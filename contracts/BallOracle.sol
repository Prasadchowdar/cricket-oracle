// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

contract BallOracle {
    address public walletAddress;
    address public oracleAddress;
    address public owner;

    struct BallResult {
        string resultId;
        string matchId;
        uint256 overNumber;
        uint256 ballNumber;
        uint256 runsScored;
        bool isWicket;
        bool isFour;
        bool isSix;
        bool isDot;
        string dotOrRun;
        string boundaryResult;
        string wicketResult;
        uint256 timestamp;
        bytes signature;
    }

    mapping(string => BallResult) public results;
    string[] public resultIds;

    event BallSettled(
        string indexed resultId,
        string matchId,
        uint256 overNumber,
        uint256 ballNumber,
        string dotOrRun,
        string boundaryResult,
        string wicketResult,
        uint256 timestamp
    );

    modifier onlyOracle() {
        require(msg.sender == walletAddress, "Not authorized wallet");
        _;
    }

    constructor(address _walletAddress, address _oracleAddress) {
        walletAddress = _walletAddress;
        oracleAddress = _oracleAddress;
        owner = msg.sender;
    }

    function submitBallResult(
        string calldata resultId,
        string calldata matchId,
        uint256 overNumber,
        uint256 ballNumber,
        uint256 runsScored,
        bool isWicket,
        bool isFour,
        bool isSix,
        bool isDot,
        string calldata dotOrRun,
        string calldata boundaryResult,
        string calldata wicketResult,
        uint256 timestamp,
        bytes calldata signature
    ) external onlyOracle {
        require(bytes(results[resultId].resultId).length == 0, "Already submitted");

        bytes32 payloadHash = keccak256(
            abi.encode(
                resultId,
                matchId,
                overNumber,
                ballNumber,
                runsScored,
                isWicket,
                isFour,
                isSix,
                isDot,
                dotOrRun,
                boundaryResult,
                wicketResult,
                timestamp
            )
        );
        require(recoverSigner(payloadHash, signature) == oracleAddress, "Invalid oracle signature");

        results[resultId] = BallResult({
            resultId: resultId,
            matchId: matchId,
            overNumber: overNumber,
            ballNumber: ballNumber,
            runsScored: runsScored,
            isWicket: isWicket,
            isFour: isFour,
            isSix: isSix,
            isDot: isDot,
            dotOrRun: dotOrRun,
            boundaryResult: boundaryResult,
            wicketResult: wicketResult,
            timestamp: timestamp,
            signature: signature
        });
        resultIds.push(resultId);

        emit BallSettled(resultId, matchId, overNumber, ballNumber, dotOrRun, boundaryResult, wicketResult, timestamp);
    }

    function getResult(string calldata resultId) external view returns (BallResult memory) {
        return results[resultId];
    }

    function getTotalResults() external view returns (uint256) {
        return resultIds.length;
    }

    function updateWallet(address _newWallet) external {
        require(msg.sender == owner, "Not owner");
        walletAddress = _newWallet;
    }

    function updateOracle(address _newOracle) external {
        require(msg.sender == owner, "Not owner");
        oracleAddress = _newOracle;
    }

    function recoverSigner(bytes32 payloadHash, bytes memory signature) internal pure returns (address) {
        require(signature.length == 65, "Invalid signature length");

        bytes32 r;
        bytes32 s;
        uint8 v;
        assembly ("memory-safe") {
            r := mload(add(signature, 32))
            s := mload(add(signature, 64))
            v := byte(0, mload(add(signature, 96)))
        }

        if (v < 27) {
            v += 27;
        }
        require(v == 27 || v == 28, "Invalid signature version");

        return ecrecover(payloadHash, v, r, s);
    }
}
