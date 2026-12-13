package world

func (world *World) Neighbors(pos Position) []Position {
	neighbors := make([]Position, 0, 4)

	for _, dir := range CardinalDirections {
		next := pos.Add(dir)

		if world.IsWalkable(next) {
			neighbors = append(neighbors, next)
		}
	}

	return neighbors
}

func (world *World) DistancesFrom(start Position) map[Position]int {
	distances := make(map[Position]int)

	if !world.IsWalkable(start) {
		return distances
	}

	queue := []Position{start}

	distances[start] = 0

	for head := 0; head < len(queue); head++ {
		current := queue[head]

		for _, next := range world.Neighbors(current) {
			if _, visited := distances[next]; visited {
				continue
			}

			distances[next] = distances[current] + 1
			queue = append(queue, next)
		}
	}

	return distances
}

func (world *World) UpdateMinDistances(origin Position, minDistances map[Position]int) {
	distances := world.DistancesFrom(origin)

	for pos, distance := range distances {
		previous, exists := minDistances[pos]

		if !exists || distance < previous {
			minDistances[pos] = distance
		}
	}
}

func (world *World) WalkablePositions() []Position {
	positions := make([]Position, 0)

	for y := 0; y < world.Height; y++ {
		for x := 0; x < world.Width; x++ {
			pos := Position{X: x, Y: y}

			if world.IsWalkable(pos) {
				positions = append(positions, pos)
			}
		}
	}

	return positions
}

func (world *World) IsConnected() bool {
	positions := world.WalkablePositions()

	if len(positions) == 0 {
		return false
	}

	distances := world.DistancesFrom(positions[0])

	return len(distances) == len(positions)
}
