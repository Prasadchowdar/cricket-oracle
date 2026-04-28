// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

contract OverOracle {
    address public walletAddress;
    address public oracleAddress;
    address public owner;

    struct OverResult {
        string resultId;
        string matchId;
        uint256 overNumber;
        uint256 totalRuns;
        uint256 totalFours;
        uint256 totalSixes;
        uint256 totalWickets;
        uint256 economy;
        string runsOverUnder;
        string foursResult;
        string sixesResult;
        string wicketResult;
        string maidenResult;
        uint256 timestamp;
        bytes signature;
    }

    mapping(string => OverResult) public results;
    string[] public resultIds;

    event OverSettled(
        string indexed resultId,
        string matchId,
        uint256 overNumber,
        uint256 totalRuns,
        string runsOverUnder,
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

    function submitOverResult(
        string calldata resultId,
        string calldata matchId,
        uint256 overNumber,
        uint256 totalRuns,
        uint256 totalFours,
        uint256 totalSixes,
        uint256 totalWickets,
        uint256 economy,
        string calldata runsOverUnder,
        string calldata foursResult,
        string calldata sixesResult,
        string calldata wicketResult,
        string calldata maidenResult,
        uint256 timestamp,
        bytes calldata signature
    ) external onlyOracle {
        require(bytes(results[resultId].resultId).length == 0, "Already submitted");

        bytes32 payloadHash = keccak256(
            abi.encode(
                resultId,
                matchId,
                overNumber,
                totalRuns,
                totalFours,
                totalSixes,
                totalWickets,
                economy,
                runsOverUnder,
                foursResult,
                sixesResult,
                wicketResult,
                maidenResult,
                timestamp
            )
        );
        require(recoverSigner(payloadHash, signature) == oracleAddress, "Invalid oracle signature");

        results[resultId] = OverResult({
            resultId: resultId,
            matchId: matchId,
            overNumber: overNumber,
            totalRuns: totalRuns,
            totalFours: totalFours,
            totalSixes: totalSixes,
            totalWickets: totalWickets,
            economy: economy,
            runsOverUnder: runsOverUnder,
            foursResult: foursResult,
            sixesResult: sixesResult,
            wicketResult: wicketResult,
            maidenResult: maidenResult,
            timestamp: timestamp,
            signature: signature
        });
        resultIds.push(resultId);

        emit OverSettled(resultId, matchId, overNumber, totalRuns, runsOverUnder, timestamp);
    }

    function getResult(string calldata resultId) external view returns (OverResult memory) {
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
