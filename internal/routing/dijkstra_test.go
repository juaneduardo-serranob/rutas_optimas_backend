package routing_test

import (
	"reflect"
	"testing"

	"rutasoptimas/internal/routing"
)

func TestCalculateOptimalRoute_SampleData(t *testing.T) {
	req := routing.RouteRequest{
		AccidentLocation: "San Isidro",
		Depots:           []string{"Miraflores", "Ate"},
		Graph: routing.Graph{
			"Miraflores": map[string]float64{"San Isidro": 7, "Barranco": 3},
			"San Isidro": map[string]float64{"Miraflores": 7, "Lince": 4},
			"Barranco":   map[string]float64{"Miraflores": 3, "Surco": 5},
			"Lince":      map[string]float64{"San Isidro": 4, "Surco": 6},
			"Surco":      map[string]float64{"Barranco": 5, "Lince": 6, "Ate": 10},
			"Ate":        map[string]float64{"Surco": 10},
		},
	}

	result, err := routing.CalculateOptimalRoute(req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if result.Depot != "Miraflores" {
		t.Errorf("expected depot Miraflores, got %s", result.Depot)
	}
	expectedPath := []string{"Miraflores", "San Isidro"}
	if !reflect.DeepEqual(result.Path, expectedPath) {
		t.Errorf("expected path %v, got %v", expectedPath, result.Path)
	}
	if result.Distance != 7 {
		t.Errorf("expected distance 7, got %v", result.Distance)
	}
}

func TestCalculateOptimalRoute_Unreachable(t *testing.T) {
	req := routing.RouteRequest{
		AccidentLocation: "San Isidro",
		Depots:           []string{"Callao"},
		Graph: routing.Graph{
			"Callao": map[string]float64{"Bellavista": 5},
		},
	}

	_, err := routing.CalculateOptimalRoute(req)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if err != routing.ErrUnreachableTarget {
		t.Fatalf("expected ErrUnreachableTarget, got %v", err)
	}
}

func TestCalculateOptimalRoute_InvalidInput(t *testing.T) {
	_, err := routing.CalculateOptimalRoute(routing.RouteRequest{})
	if err != routing.ErrAccidentRequired {
		t.Fatalf("expected ErrAccidentRequired, got %v", err)
	}
}

