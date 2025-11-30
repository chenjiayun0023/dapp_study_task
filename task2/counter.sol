// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

contract SimpleCounter {
    uint256 private count;
    address public owner;

    // 事件：记录计数变化
    event CountIncremented(uint256 newCount, address indexed by);
    event CountDecremented(uint256 newCount, address indexed by);
    event CountReset(uint256 newCount, address indexed by);

    constructor() {
        owner = msg.sender;
        count = 0;
    }

    // 增加计数
    function increment() public {
        count++;
        emit CountIncremented(count, msg.sender);
    }

    // 减少计数
    function decrement() public {
        require(count > 0, "Counter: count cannot be negative");
        count--;
        emit CountDecremented(count, msg.sender);
    }


    // 获取当前计数
    function getCount() public view returns (uint256) {
        return count;
    }

    // 重置计数（仅合约所有者）
    function reset() public {
        require(msg.sender == owner, "Counter: only owner can reset");
        count = 0;
        emit CountReset(count, msg.sender);
    }
}


