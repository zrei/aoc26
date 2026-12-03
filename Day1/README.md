AOC 2026 in golang because I use golang for work now.

<h2>Part 1</h2>
Nothing special, just a priority queue that uses the number of occurences as the sorting value. Pop the top three items off the pq and you have the solution.

<h2>Part 2</h2>
Negate the number of occurences and reuse the same strategy. Now the items are sorted from lowest occurences at the top of the pq.