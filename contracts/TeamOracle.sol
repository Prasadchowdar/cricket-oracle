// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

contract TeamOracle {
    address public walletAddress;
    address public oracleAddress;
    address public owner;

    struct TeamUpdate {
        string resultId;
        string matchId;
        uint256 overNumber;
        uint256 totalRuns;
        uint256 totalWickets;
        uint256 totalFours;
        uint256 totalSixes;
        uint256 runRate;
        uint256 projectedTotal;
        string totalOverUnder;
        string powerplayResult;
        string firstTenResult;
        uint256 timestamp;
        bytes signature;
    }

    mapping(string => TeamUpdate) public updates;
    string[] public updateIds;

    event TeamUpdated(
        string indexed resultId,
        string matchId,
        uint256 overNumber,
        uint256 totalRuns,
        uint256 projectedTotal,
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

    function submitTeamUpdate(
        string calldata resultId,
        string calldata matchId,
        uint256 overNumber,
        uint256 totalRuns,
        uint256 totalWickets,
        uint256 totalFours,
        uint256 totalSixes,
        uint256 runRate,
        uint256 projectedTotal,
        string calldata totalOverUnder,
        string calldata powerplayResult,
        string calldata firstTenResult,
        uint256 timestamp,
        bytes calldata signature
    ) external onlyOracle {
        require(bytes(updates[resultId].resultId).length == 0, "Already submitted");

        bytes32 payloadHash = keccak256(
            abi.encode(
                resultId,
                matchId,
                overNumber,
                totalRuns,
                totalWickets,
                totalFours,
                totalSixes,
                runRate,
                projectedTotal,
                totalOverUnder,
                powerplayResult,
                firstTenResult,
                timestamp
            )
        );
        require(recoverSigner(payloadHash, signature) == oracleAddress, "Invalid oracle signature");

        updates[resultId] = TeamUpdate({
            resultId: resultId,
            matchId: matchId,
            overNumber: overNumber,
            totalRuns: totalRuns,
            totalWickets: totalWickets,
            totalFours: totalFours,
            totalSixes: totalSixes,
            runRate: runRate,
            projectedTotal: projectedTotal,
            totalOverUnder: totalOverUnder,
            powerplayResult: powerplayResult,
            firstTenResult: firstTenResult,
            timestamp: timestamp,
            signature: signature
        });
        updateIds.push(resultId);

        emit TeamUpdated(resultId, matchId, overNumber, totalRuns, projectedTotal, timestamp);
    }

    function getUpdate(string calldata resultId) external view returns (TeamUpdate memory) {
        return updates[resultId];
    }

    function getTotalUpdates() external view returns (uint256) {
        return updateIds.length;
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
