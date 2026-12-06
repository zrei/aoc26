Grid was repesented as a two-way map.

<h2>Part one</h2>
Peel off each outer layer of the grid by finding all lights that have 2 or 3 connections only and then removing these lights from both directions of the map.

Once you're left with only one light in the map, that's the center light.

<h2>Part two</h2>
Reconstructed the entire grid as an array of arrays by first iterating through the outermost layer. Then you can just iterate row by row or col by col to get the rest of the grid relative to the outermost layer that was built.

Then by calculating how the cartesian distance between two known points has been scaled for the constructed grid, the final coordinates of light 2026 can be calculated.