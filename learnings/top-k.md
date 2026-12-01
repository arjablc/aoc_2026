# Keeping the top three

- Instead of sorting every count, visit each map entry and keep the best three seen so far.
- Insert a better candidate in its ranked spot, shift lower candidates down, and drop the old third if needed.
- For a fixed three spots, selection takes O(u) time for u distinct values instead of O(u log u) sorting time.
