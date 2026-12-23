package generalpurpose

import (
	"context"
	"fmt"

	"github.com/akyriako/o7k-opentelekomcloud-plugin/internal/plugin"
	"github.com/akyriako/o7k/pluginsdk"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/gpfs"
)

type Resource struct {
	plugin *plugin.Plugin
}

func NewSFSGeneralPurpose(p *plugin.Plugin) *Resource {
	return &Resource{plugin: p}
}

func (r *Resource) Service() string {
	return "sfs"
}

func (r *Resource) Kind() string {
	return "sfs-generalpurpose"
}

func (r *Resource) Title() string {
	return "SFS General Purpose File Systems"
}

func (r *Resource) Aliases() []string {
	return []string{"sfs-gpfs"}
}

func (r *Resource) Columns() []pluginsdk.Column {
	return []pluginsdk.Column{
		{Key: "name", Title: "NAME", MinWidth: 24, Flex: 1},
		{Key: "location", Title: "LOCATION", MinWidth: 14},
		{Key: "created", Title: "CREATED", MinWidth: 20},
	}
}

func (r *Resource) List(ctx context.Context) ([]pluginsdk.Row, error) {
	client, err := r.plugin.GPFS(ctx)
	if err != nil {
		return nil, err
	}

	result, err := client.ListFS(&gpfs.ListFSInput{BucketType: "SFS"})
	if err != nil {
		return nil, fmt.Errorf("listing GP file systems: %w", err)
	}

	rows := make([]pluginsdk.Row, 0, len(result.Buckets))

	for _, fs := range result.Buckets {
		rows = append(rows, pluginsdk.Row{
			ID: fs.Name,
			Fields: map[string]string{
				"name":     fs.Name,
				"location": fs.Location,
				"created":  fs.CreationDate.Format("2006-01-02 15:04:05"),
			},
		})
	}

	return rows, nil
}

func (r *Resource) Commands() []pluginsdk.Command {
	return []pluginsdk.Command{
		{Key: "s", Description: "Show", Default: true},
		{Key: "ctrl+d", Description: "Delete", StatusLabel: "Deleting", RequiresConfirmation: true, ConfirmationMessage: "Delete SFS general-purpose file system?"},
	}
}

func (r *Resource) Execute(ctx context.Context, command pluginsdk.Command, row pluginsdk.Row) (pluginsdk.Result, error) {
	switch command.Key {
	case "s":
		return r.show(ctx, row)
	case "ctrl+d":
		return r.delete(ctx, row)
	}

	return pluginsdk.Result{}, nil
}
