# Day 1 Solutions

Turn the dial

## Part 1

Initially I did a while loop to ensure the dial number stays in range, then I referred to a friend's C# code and changed to modulus `%` instead.

## Part 2

Honestly I didn't refer to anyone else's code nor did I use AI, but I still don't understand why this part of the code works:

```go
if beforePosition == 0 {
    zeros--
}

if position == 0 {
    zeros++
}
```

## Timings 

Part 1 took: 11.7474ms
Part 2 took: 639.4µs