<h2>Part 1</h2>
Nothing too complicated, just need to remember to check whether we have to cross over to the next set of waypoints for each instruction. If for the current set of waypoints the next colored waypoint that we want to go to is behind the us, we have to move to the next set first.

<h2>Part 2</h2>
This is more of a logic puzzle. If we start at red and run through all the red instructions, then the move with the highest count would be to go to violet, which is at the end of the set. Moving to the same colored waypoint will always have the highest count. From there, going to blue. Essentially it's always best to move to the colored waypoint that is behind the current one in the sequence and then stick to that waypoint until you've exhausted all instructions.

I accounted for the case where there are instructions of one kind entirely missing from the sequence but I don't think that's the case in the actual input.