package topology

import (
	"fmt"
	"sort"
	"strconv"

	"github.com/cldsty/log-parser/internal/domain"
)

const (
	nodeVertexPrefix = "node:"
	portVertexPrefix = "port:"
)

// BuildGraph builds a node-to-port topology graph.
func BuildGraph(logID int64, nodes []domain.Node, ports []domain.Port) (domain.TopologyGraph, error) {
	builder := Builder{}
	return builder.Build(logID, nodes, ports)
}

// Builder builds topology graphs.
type Builder struct {
}

// Build creates graph vertices and ownership edges from nodes and ports.
func (Builder) Build(logID int64, nodes []domain.Node, ports []domain.Port) (domain.TopologyGraph, error) {
	graph := domain.TopologyGraph{
		LogID: logID,
		Nodes: make([]domain.TopologyNode, 0, len(nodes)),
		Ports: make([]domain.TopologyPort, 0, len(ports)),
		Edges: make([]domain.TopologyEdge, 0, len(ports)),
	}

	nodesByGUID := make(map[string]domain.Node, len(nodes))
	for _, node := range nodes {
		if node.NodeGUID == "" {
			return domain.TopologyGraph{}, fmt.Errorf("node %q has empty NodeGUID", node.Description)
		}
		if _, exists := nodesByGUID[node.NodeGUID]; exists {
			return domain.TopologyGraph{}, fmt.Errorf("duplicated node guid %s", node.NodeGUID)
		}

		nodesByGUID[node.NodeGUID] = node
		graph.Nodes = append(graph.Nodes, buildTopologyNode(node))
	}

	for _, port := range ports {
		if port.NodeGUID == "" {
			return domain.TopologyGraph{}, fmt.Errorf("port %d has empty NodeGUID", port.PortNum)
		}
		node, ok := nodesByGUID[port.NodeGUID]
		if !ok {
			return domain.TopologyGraph{}, fmt.Errorf("port %s:%d references unknown node", port.NodeGUID, port.PortNum)
		}

		graph.Ports = append(graph.Ports, buildTopologyPort(port))
		graph.Edges = append(graph.Edges, domain.TopologyEdge{
			LogID: logID,
			From:  NodeVertexID(node.NodeGUID),
			To:    PortVertexID(port.NodeGUID, port.PortNum),
			Type:  domain.EdgeTypeOwns,
		})

	}

	sortGraph(&graph)
	return graph, nil
}

// NodeVertexID returns the stable graph id for a node.
func NodeVertexID(nodeGUID string) string {
	return nodeVertexPrefix + nodeGUID
}

// PortVertexID returns the stable graph id for a port.
func PortVertexID(nodeGUID string, portNum int) string {
	return portVertexPrefix + nodeGUID + ":" + strconv.Itoa(portNum)
}

func buildTopologyNode(node domain.Node) domain.TopologyNode {
	return domain.TopologyNode{
		ID:       NodeVertexID(node.NodeGUID),
		NodeID:   node.ID,
		GUID:     node.NodeGUID,
		Name:     node.Description,
		Type:     node.Type,
		NumPorts: node.NumPorts,
	}
}

func buildTopologyPort(port domain.Port) domain.TopologyPort {
	return domain.TopologyPort{
		ID:           PortVertexID(port.NodeGUID, port.PortNum),
		PortID:       port.ID,
		NodeID:       port.NodeID,
		NodeGUID:     port.NodeGUID,
		PortGUID:     port.PortGUID,
		PortNum:      port.PortNum,
		PortState:    port.PortState,
		PortPhyState: port.PortPhyState,
	}
}

func sortGraph(graph *domain.TopologyGraph) {
	sort.Slice(graph.Nodes, func(i, j int) bool {
		return graph.Nodes[i].ID < graph.Nodes[j].ID
	})
	sort.Slice(graph.Ports, func(i, j int) bool {
		return graph.Ports[i].ID < graph.Ports[j].ID
	})
	sort.Slice(graph.Edges, func(i, j int) bool {
		if graph.Edges[i].From == graph.Edges[j].From {
			return graph.Edges[i].To < graph.Edges[j].To
		}
		return graph.Edges[i].From < graph.Edges[j].From
	})
}
