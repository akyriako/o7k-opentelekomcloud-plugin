package nodepools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/akyriako/o7k/pluginsdk"
	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/cce/v3/nodepools"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/cce/v3/nodes"
)

func (r *Resource) show(ctx context.Context, row pluginsdk.Row) (pluginsdk.Result, error) {
	clusterID := row.Fields["cluster_id"]
	if clusterID == "" {
		return pluginsdk.Result{}, fmt.Errorf("cluster_id is required")
	}

	nodePoolID := row.Fields["id"]
	if nodePoolID == "" {
		return pluginsdk.Result{}, fmt.Errorf("node pool id is required")
	}

	client, err := r.plugin.CCEV3(ctx)
	if err != nil {
		return pluginsdk.Result{}, fmt.Errorf("getting CCE client: %w", err)
	}

	nodePool, err := nodepools.Get(client, clusterID, nodePoolID)
	if err != nil {
		return pluginsdk.Result{}, fmt.Errorf("getting CCE node pool %q: %w", nodePoolID, err)
	}

	content, err := json.Marshal(nodePool)
	if err != nil {
		return pluginsdk.Result{}, fmt.Errorf("encoding CCE node pool %q: %w", nodePoolID, err)
	}

	return pluginsdk.Result{
		Details: &pluginsdk.Details{
			ID:      row.ID,
			Content: content,
		},
	}, nil
}

func (r *Resource) flavor(ctx context.Context, row pluginsdk.Row) (pluginsdk.Result, error) {
	return pluginsdk.Result{
		Navigate: &pluginsdk.Navigate{
			Resource: "flavors",
			Field:    "name",
			Value:    row.Fields["flavor"],
		},
	}, nil
}

func (r *Resource) securityGroup(ctx context.Context, row pluginsdk.Row) (pluginsdk.Result, error) {
	securityGroups := strings.Split(row.Fields["security_groups"], ",")
	if len(securityGroups) == 0 || securityGroups[0] == "" {
		return pluginsdk.Result{}, fmt.Errorf("node pool has no custom security groups")
	}

	return pluginsdk.Result{
		Navigate: &pluginsdk.Navigate{
			Resource: "securitygroups",
			Field:    "id",
			Value:    securityGroups[0],
		},
	}, nil
}

//func (r *Resource) scale(ctx context.Context, row pluginsdk.Row, delta int) (pluginsdk.Result, error) {
//	clusterID := row.Fields["cluster_id"]
//	if clusterID == "" {
//		return pluginsdk.Result{}, fmt.Errorf("cluster_id is required")
//	}
//
//	nodePoolID := row.Fields["id"]
//	if nodePoolID == "" {
//		return pluginsdk.Result{}, fmt.Errorf("node pool id is required")
//	}
//
//	client, err := r.plugin.CCEV3(ctx)
//	if err != nil {
//		return pluginsdk.Result{}, fmt.Errorf("getting CCE client: %w", err)
//	}
//
//	nodePool, err := nodepools.Get(client, clusterID, nodePoolID)
//	if err != nil {
//		return pluginsdk.Result{}, fmt.Errorf("getting CCE node pool %q: %w", nodePoolID, err)
//	}
//
//	nodeCount := nodePool.Spec.InitialNodeCount + delta
//	if nodeCount < 0 {
//		return pluginsdk.Result{}, fmt.Errorf("node pool cannot be scaled below 0 nodes")
//	}
//
//	opts := nodepools.UpdateOpts{
//		Metadata: nodepools.UpdateMetaData{
//			Name: nodePool.Metadata.Name,
//		},
//		Spec: nodepools.UpdateSpec{
//			NodeTemplate:     nodePool.Spec.NodeTemplate,
//			InitialNodeCount: nodeCount,
//		},
//	}
//
//	_, err = nodepools.Update(client, clusterID, nodePoolID, opts)
//	if err != nil {
//		return pluginsdk.Result{}, fmt.Errorf("scaling CCE node pool %q to %d nodes: %w", nodePoolID, nodeCount, err)
//	}
//
//	return pluginsdk.Result{RefreshOnComplete: true}, nil
//}

func (r *Resource) scale(ctx context.Context, row pluginsdk.Row, delta int) (pluginsdk.Result, error) {
	clusterID := row.Fields["cluster_id"]
	if clusterID == "" {
		return pluginsdk.Result{}, fmt.Errorf("cluster_id is required")
	}

	nodePoolID := row.Fields["id"]
	if nodePoolID == "" {
		return pluginsdk.Result{}, fmt.Errorf("node pool id is required")
	}

	scaleGroup := row.Fields["scale_group"]
	if scaleGroup == "" {
		return pluginsdk.Result{}, fmt.Errorf("scale group is required")
	}

	client, err := r.plugin.CCEV3(ctx)
	if err != nil {
		return pluginsdk.Result{}, fmt.Errorf("getting CCE client: %w", err)
	}

	nodePool, err := nodepools.Get(client, clusterID, nodePoolID)
	if err != nil {
		return pluginsdk.Result{}, fmt.Errorf("getting CCE node pool %q: %w", nodePoolID, err)
	}

	if nodePool.Status.Phase == "Synchronizing" {
		return pluginsdk.Result{}, fmt.Errorf("node pool is currently synchronizing")
	}

	if nodePool.Spec.InitialNodeCount != nodePool.Status.CurrentNode {
		return pluginsdk.Result{}, fmt.Errorf("node pool has pending scaling operations")
	}

	if delta < 0 {
		allNodes, err := nodes.List(client, clusterID, nodes.ListOpts{})
		if err != nil {
			return pluginsdk.Result{}, fmt.Errorf("listing CCE nodes: %w", err)
		}

		groupCount := 0

		for _, node := range allNodes {
			if node.Metadata.Annotations["kubernetes.io/node-pool.id"] == nodePoolID &&
				node.Spec.Az == row.Fields["az"] &&
				node.Spec.Flavor == row.Fields["flavor"] {
				groupCount++
			}
		}

		if groupCount+delta < 0 {
			return pluginsdk.Result{}, fmt.Errorf(
				"scaling group %q cannot be scaled below 0 nodes", scaleGroup,
			)
		}
	}

	nodeCount := nodePool.Status.CurrentNode + delta
	if nodeCount < 0 {
		return pluginsdk.Result{}, fmt.Errorf("node pool cannot be scaled below 0 nodes")
	}

	body := map[string]any{
		"kind":       "NodePool",
		"apiVersion": "v3",
		"spec": map[string]any{
			"desiredNodeCount": nodeCount,
			"scaleGroups":      []string{scaleGroup},
		},
	}

	url := client.ServiceURL(
		"clusters", clusterID,
		"nodepools", nodePoolID,
		"operation", "scale",
	)

	retryCount := 0

	resp, err := client.Post(url, body, nil, &golangsdk.RequestOpts{
		OkCodes:    []int{202},
		RetryCount: &retryCount,
	})
	if err != nil {
		return pluginsdk.Result{}, fmt.Errorf(
			"scaling CCE node pool %q group %q to %d total nodes: %w",
			nodePoolID, scaleGroup, nodeCount, err,
		)
	}
	defer resp.Body.Close()

	return pluginsdk.Result{RefreshOnComplete: true}, nil
}
