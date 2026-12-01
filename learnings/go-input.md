# Go input learnings

- `bufio.Scanner` reads lines incrementally and handles buffering; check its error and configure its token limit when needed.
- An `io.Reader` can represent an open file or an in-memory string, so both can feed the same scanner.
- A channel producer can block if its consumer stops early; cancellation lets the producer stop. The sender should close its output channel.
- `iter.Seq` produces values on demand without a producer goroutine; breaking the loop signals the iterator to stop.
