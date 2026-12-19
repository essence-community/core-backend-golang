package cluster

import (
	"testing"

	"ungate/cluster/clusterv1"
)

func TestGeneratedService(t *testing.T) {
	var _ clusterv1.ClusterServer = clusterv1.UnimplementedClusterServer{}
	if clusterv1.Cluster_ServiceDesc.ServiceName != "cluster.v1.Cluster" {
		t.Fatalf("service %s", clusterv1.Cluster_ServiceDesc.ServiceName)
	}
	pong := &clusterv1.PongResponse{RequestId: "1", Data: []byte(`{"users":[]}`)}
	if len(pong.GetData()) == 0 {
		t.Fatal("pong data")
	}
}
