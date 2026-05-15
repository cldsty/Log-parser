package topology

import (
	"testing"

	"github.com/cldsty/log-parser/internal/domain"
)

func TestBuildGraph(t *testing.T) {
	nodes := []domain.Node{
		{
			ID:          1,
			Description: "HOST_1",
			NumPorts:    1,
			Type:        domain.NodeTypeHost,
			NodeGUID:    "0xhost1",
		},
		{
			ID:          2,
			Description: "SWITCH_1",
			NumPorts:    65,
			Type:        domain.NodeTypeSwitch,
			NodeGUID:    "0xswitch1",
		},
	}
	ports := []domain.Port{
		{
			ID:           10,
			NodeID:       1,
			NodeGUID:     "0xhost1",
			PortGUID:     "0xhost1",
			PortNum:      1,
			PortState:    4,
			PortPhyState: 5,
		},
		{
			ID:           20,
			NodeID:       2,
			NodeGUID:     "0xswitch1",
			PortGUID:     "0xswitch1",
			PortNum:      33,
			PortState:    4,
			PortPhyState: 5,
		},
	}

	graph, err := BuildGraph(100, nodes, ports)
	if err != nil {
		t.Fatalf("BuildGraph returned error: %v", err)
	}

	if graph.LogID != 100 {
		t.Fatalf("expected log id 100, got %d", graph.LogID)
	}
	if len(graph.Nodes) != 2 {
		t.Fatalf("expected 2 topology nodes, got %d", len(graph.Nodes))
	}
	if len(graph.Ports) != 2 {
		t.Fatalf("expected 2 topology ports, got %d", len(graph.Ports))
	}
	if len(graph.Edges) != 2 {
		t.Fatalf("expected 2 topology edges, got %d", len(graph.Edges))
	}

	if graph.Edges[0].Type != domain.EdgeTypeOwns {
		t.Fatalf("expected owns edge, got %s", graph.Edges[0].Type)
	}
	if graph.Edges[0].From != "node:0xhost1" {
		t.Fatalf("expected first edge from node:0xhost1, got %s", graph.Edges[0].From)
	}
	if graph.Edges[0].To != "port:0xhost1:1" {
		t.Fatalf("expected first edge to port:0xhost1:1, got %s", graph.Edges[0].To)
	}
}

func TestBuildGraphRejectsPortWithoutNode(t *testing.T) {
	nodes := []domain.Node{
		{
			Description: "HOST_1",
			Type:        domain.NodeTypeHost,
			NodeGUID:    "0xhost1",
		},
	}
	ports := []domain.Port{
		{
			NodeGUID: "0xmissing",
			PortNum:  1,
		},
	}

	_, err := BuildGraph(1, nodes, ports)
	if err == nil {
		t.Fatal("expected error for port that references unknown node")
	}
}

func TestVertexIDs(t *testing.T) {
	if got := NodeVertexID("0xswitch1"); got != "node:0xswitch1" {
		t.Fatalf("unexpected node vertex id: %s", got)
	}
	if got := PortVertexID("0xswitch1", 33); got != "port:0xswitch1:33" {
		t.Fatalf("unexpected port vertex id: %s", got)
	}
}
