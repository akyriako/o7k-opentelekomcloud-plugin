package turbo

import (
	"context"
	"fmt"

	"github.com/akyriako/o7k-opentelekomcloud-plugin/internal/plugin"
	"github.com/akyriako/o7k/pluginsdk"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/sfs_turbo/v1/shares"
)

type Resource struct {
	plugin *plugin.Plugin
}

func NewSFSTurbo(p *plugin.Plugin) *Resource {
	return &Resource{plugin: p}
}

func (r *Resource) Service() string {
	return "sfs"
}

func (r *Resource) Kind() string {
	return "sfs-turbo"
}

func (r *Resource) Title() string {
	return "SFS Turbo File Systems"
}

func (r *Resource) Aliases() []string {
	return []string{"sfsturbo"}
}

func (r *Resource) Columns() []pluginsdk.Column {
	return []pluginsdk.Column{
		{Key: "name", Title: "NAME", MinWidth: 24, Flex: 1},
		{Key: "status", Title: "STATUS", MinWidth: 12},
		{Key: "type", Title: "TYPE", MinWidth: 14},
		{Key: "protocol", Title: "PROTOCOL", MinWidth: 10},
		{Key: "size", Title: "SIZE (GB)", MinWidth: 12},
		{Key: "available", Title: "AVAILABLE (GB)", MinWidth: 16},
		{Key: "az", Title: "AZ", MinWidth: 12},
		{Key: "mount", Title: "MOUNT POINT", MinWidth: 24},
		{Key: "created", Title: "CREATED", MinWidth: 20},
	}
}

func (r *Resource) List(ctx context.Context) ([]pluginsdk.Row, error) {
	client, err := r.plugin.SFSTurboV1(ctx)
	if err != nil {
		return nil, err
	}

	result, err := shares.List(client, shares.ListOpts{})
	if err != nil {
		return nil, fmt.Errorf("listing SFS Turbo file systems: %w", err)
	}

	rows := make([]pluginsdk.Row, 0, len(result))

	for _, fs := range result {
		rows = append(rows, pluginsdk.Row{
			ID: fs.ID,
			Fields: map[string]string{
				"id":                fs.ID,
				"name":              fs.Name,
				"status":            fs.Status,
				"type":              fs.ShareType,
				"protocol":          fs.ShareProto,
				"size":              fs.Size,
				"available":         fs.AvailCapacity,
				"az":                fs.AvailabilityZone,
				"mount":             fs.ExportLocation,
				"created":           fs.CreatedAt,
				"vpc_id":            fs.VpcID,
				"subnet_id":         fs.SubnetID,
				"security_group_id": fs.SecurityGroupID,
			},
		})
	}

	return rows, nil
}

func (r *Resource) Commands() []pluginsdk.Command {
	return []pluginsdk.Command{
		{Key: "s", Description: "Show", Default: true},
		{Key: "shift-v", Description: "VPC"},
		{Key: "shift-s", Description: "Subnet"},
		{Key: "shift-g", Description: "Security Group"},
		{
			Key:                  "ctrl+d",
			Description:          "Delete",
			StatusLabel:          "Deleting",
			RequiresConfirmation: true,
			ConfirmationMessage:  "Delete SFS Turbo file system?",
		},
	}
}

func (r *Resource) Execute(ctx context.Context, command pluginsdk.Command, row pluginsdk.Row) (pluginsdk.Result, error) {
	switch command.Key {
	case "s":
		return r.show(ctx, row)
	case "shift-v":
		return r.vpc(row)
	case "shift-s":
		return r.subnet(row)
	case "shift-g":
		return r.securityGroup(row)
	case "ctrl+d":
		return r.delete(ctx, row)
	}

	return pluginsdk.Result{}, nil
}
