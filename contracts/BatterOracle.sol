// SPDX-License-Identifier: MIT
pragma solidity ^0.8.19;

contract BatterOracle {
    address public walletAddress;
    address public oracleAddress;
    address public owner;

    struct BatterResult {
        string resultId;
        string matchId;
        string batsmanName;
        uint256 runs;
        uint256 fours;
        uint256 sixes;
        uint256 ballsFaced;
        uint256 strikeRate;
        string dismissalType;
        string runsOverUnder;
        string foursResult;
        string sixesResult;
        string srResult;
        uint256 timestamp;
        bytes signature;
    }

    mapping(string => BatterResult) public results;
    string[] public resultIds;

    event BatterSettled(
        string indexed resultId,
        string matchId,
        string batsmanName,
        uint256 runs,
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

    function submitBatterResult(
        string calldata resultId,
        string calldata matchId,
        string calldata batsmanName,
        uint256 runs,
        uint256 fours,
        uint256 sixes,
        uint256 ballsFaced,
        uint256 strikeRate,
        string calldata dismissalType,
        string calldata runsOverUnder,
        string calldata foursResult,
        string calldata sixesResult,
        string calldata srResult,
        uint256 timestamp,
        bytes calldata signature
    ) external onlyOracle {
        require(bytes(results[resultId].resultId).length == 0, "Already submitted");

        bytes32 payloadHash = keccak256(
            abi.encode(
                resultId,
                matchId,
                batsmanName,
                runs,
                fours,
                sixes,
                ballsFaced,
                strikeRate,
                dismissalType,
                runsOverUnder,
                foursResult,
                sixesResult,
                srResult,
                timestamp
            )
        );
        require(recoverSigner(payloadHash, signature) == oracleAddress, "Invalid oracle signature");

        results[resultId] = BatterResult({
            resultId: resultId,
            matchId: matchId,
            batsmanName: batsmanName,
            runs: runs,
            fours: fours,
            sixes: sixes,
            ballsFaced: ballsFaced,
            strikeRate: strikeRate,
            dismissalType: dismissalType,
            runsOverUnder: runsOverUnder,
            foursResult: foursResult,
            sixesResult: sixesResult,
            srResult: srResult,
            timestamp: timestamp,
            signature: signature
        });
        resultIds.push(resultId);

        emit BatterSettled(resultId, matchId, batsmanName, runs, runsOverUnder, timestamp);
    }

    function getResult(string calldata resultId) external view returns (BatterResult memory) {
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
