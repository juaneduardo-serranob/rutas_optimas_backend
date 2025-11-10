package routing

import (
	"errors"
	"fmt"
	"math"
)

var (
	ErrAccidentRequired  = errors.New("la ubicación del accidente es requerida")
	ErrNoDepotsProvided  = errors.New("se requiere al menos un depósito")
	ErrEmptyGraph        = errors.New("el grafo no puede estar vacío")
	ErrUnreachableTarget = errors.New("la ubicación del accidente no es alcanzable desde los depósitos proporcionados")
)

type Graph map[string]map[string]float64

type RouteRequest struct {
	AccidentLocation string   `json:"accidentLocation"`
	Depots           []string `json:"depots"`
	Graph            Graph    `json:"graph"`
}

type RouteResult struct {
	Depot    string   `json:"fromDepot"`
	Path     []string `json:"path"`
	Distance float64  `json:"distance"`
}

func CalculateOptimalRoute(req RouteRequest) (RouteResult, error) {
	if req.AccidentLocation == "" {
		return RouteResult{}, ErrAccidentRequired
	}
	if len(req.Depots) == 0 {
		return RouteResult{}, ErrNoDepotsProvided
	}
	if len(req.Graph) == 0 {
		return RouteResult{}, ErrEmptyGraph
	}

	var best RouteResult
	best.Distance = math.Inf(1)

	for _, depot := range req.Depots {
		path, distance, err := shortestPath(req.Graph, depot, req.AccidentLocation)
		if err != nil {
			continue
		}
		if distance < best.Distance {
			best = RouteResult{
				Depot:    depot,
				Path:     path,
				Distance: distance,
			}
		}
	}

	if math.IsInf(best.Distance, 1) {
		return RouteResult{}, ErrUnreachableTarget
	}

	return best, nil
}

type nodeDistance struct {
	node     string
	distance float64
}

type priorityQueue []nodeDistance

func (pq *priorityQueue) push(nd nodeDistance) {
	*pq = append(*pq, nd)
	pq.up(len(*pq) - 1)
}

func (pq *priorityQueue) pop() (nodeDistance, bool) {
	if len(*pq) == 0 {
		return nodeDistance{}, false
	}

	top := (*pq)[0]
	lastIdx := len(*pq) - 1
	(*pq)[0] = (*pq)[lastIdx]
	*pq = (*pq)[:lastIdx]
	pq.down(0)
	return top, true
}

func (pq *priorityQueue) up(idx int) {
	for idx > 0 {
		parent := (idx - 1) / 2
		if (*pq)[parent].distance <= (*pq)[idx].distance {
			break
		}
		(*pq)[parent], (*pq)[idx] = (*pq)[idx], (*pq)[parent]
		idx = parent
	}
}

func (pq *priorityQueue) down(idx int) {
	length := len(*pq)
	for {
		left := 2*idx + 1
		right := left + 1
		smallest := idx

		if left < length && (*pq)[left].distance < (*pq)[smallest].distance {
			smallest = left
		}
		if right < length && (*pq)[right].distance < (*pq)[smallest].distance {
			smallest = right
		}
		if smallest == idx {
			break
		}

		(*pq)[idx], (*pq)[smallest] = (*pq)[smallest], (*pq)[idx]
		idx = smallest
	}
}

func shortestPath(g Graph, source, target string) ([]string, float64, error) {
	if _, ok := g[source]; !ok {
		return nil, 0, fmt.Errorf("el depósito %q no existe en el grafo", source)
	}
	if _, ok := g[target]; !ok {
		return nil, 0, fmt.Errorf("el destino %q no existe en el grafo", target)
	}

	distances := make(map[string]float64, len(g))
	previous := make(map[string]string, len(g))
	visited := make(map[string]bool, len(g))

	for node := range g {
		distances[node] = math.Inf(1)
	}
	distances[source] = 0

	pq := &priorityQueue{}
	pq.push(nodeDistance{node: source, distance: 0})

	for {
		current, ok := pq.pop()
		if !ok {
			break
		}

		if visited[current.node] {
			continue
		}
		visited[current.node] = true

		if current.node == target {
			break
		}

		for neighbor, weight := range g[current.node] {
			if weight < 0 {
				return nil, 0, errors.New("el grafo contiene pesos negativos")
			}

			newDistance := distances[current.node] + weight
			if newDistance < distances[neighbor] {
				distances[neighbor] = newDistance
				previous[neighbor] = current.node
				pq.push(nodeDistance{node: neighbor, distance: newDistance})
			}
		}
	}

	if math.IsInf(distances[target], 1) {
		return nil, 0, ErrUnreachableTarget
	}

	path := []string{target}
	for node := target; node != source; {
		prev, ok := previous[node]
		if !ok {
			return nil, 0, errors.New("no se pudo reconstruir la ruta")
		}
		path = append([]string{prev}, path...)
		node = prev
	}

	return path, distances[target], nil
}

