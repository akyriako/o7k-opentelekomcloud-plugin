package turbo

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/akyriako/o7k/pluginsdk"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/sfs_turbo/v1/shares"
)

func (r *Resource) show(ctx context.Context, row pluginsdk.Row) (pluginsdk.Result, error) {
	client, err := r.plugin.SFSTurboV1(ctx)
	if err != nil {
		return pluginsdk.Result{}, err
	}

	fs, err := shares.Get(client, row.ID)
	if err != nil {
		return pluginsdk.Result{}, fmt.Errorf(
			"getting SFS Turbo file system %q: %w", row.ID, err,
		)
	}

	content, err := json.Marshal(fs)
	if err != nil {
		return pluginsdk.Result{}, fmt.Errorf(
			"marshalling SFS Turbo file system %q: %w", row.ID, err,
		)
	}

	return pluginsdk.Result{
		Details: &pluginsdk.Details{
			ID:      row.ID,
			Content: content,
		},
	}, nil
}

func (r *Resource) delete(ctx context.Context, row pluginsdk.Row) (pluginsdk.Result, error) {
	client, err := r.plugin.SFSTurboV1(ctx)
	if err != nil {
		return pluginsdk.Result{}, err
	}

	if err := shares.Delete(client, row.ID); err != nil {
		return pluginsdk.Result{}, fmt.Errorf(
			"deleting SFS Turbo file system %q: %w", row.ID, err,
		)
	}

	return pluginsdk.Result{
		RefreshOnComplete: true,
	}, nil
}

func (r *Resource) vpc(row pluginsdk.Row) (pluginsdk.Result, error) {
	id := row.Fields["vpc_id"]
	if id == "" {
		return pluginsdk.Result{}, fmt.Errorf("no VPC associated with file system %q", row.ID)
	}

	return pluginsdk.Result{
		Navigate: &pluginsdk.Navigate{
			Resource: "routers",
			Field:    "id",
			Value:    id,
		},
	}, nil
}

func (r *Resource) subnet(row pluginsdk.Row) (pluginsdk.Result, error) {
	id := row.Fields["subnet_id"]
	if id == "" {
		return pluginsdk.Result{}, fmt.Errorf("no subnet associated with file system %q", row.ID)
	}

	return pluginsdk.Result{
		Navigate: &pluginsdk.Navigate{
			Resource: "subnets",
			Field:    "network_id",
			Value:    id,
		},
	}, nil
}

func (r *Resource) securityGroup(row pluginsdk.Row) (pluginsdk.Result, error) {
	id := row.Fields["security_group_id"]
	if id == "" {
		return pluginsdk.Result{}, fmt.Errorf("no security group associated with file system %q", row.ID)
	}

	return pluginsdk.Result{
		Navigate: &pluginsdk.Navigate{
			Resource: "securitygroups",
			Field:    "id",
			Value:    id,
		},
	}, nil
}
