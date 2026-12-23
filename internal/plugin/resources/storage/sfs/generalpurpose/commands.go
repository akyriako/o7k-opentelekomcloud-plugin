package generalpurpose

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/akyriako/o7k/pluginsdk"
)

func (r *Resource) show(ctx context.Context, row pluginsdk.Row) (pluginsdk.Result, error) {
	client, err := r.plugin.GPFS(ctx)
	if err != nil {
		return pluginsdk.Result{}, err
	}

	rules, err := client.GetFSAccessRules(row.ID)
	if err != nil {
		return pluginsdk.Result{}, fmt.Errorf(
			"getting GP file system %q access rules: %w",
			row.ID, err,
		)
	}

	details := map[string]any{
		"name":         row.Fields["name"],
		"location":     row.Fields["location"],
		"created":      row.Fields["created"],
		"access_rules": rules.Statement,
	}

	content, err := json.Marshal(details)
	if err != nil {
		return pluginsdk.Result{}, fmt.Errorf(
			"marshalling GP file system %q details: %w",
			row.ID, err,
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
	client, err := r.plugin.GPFS(ctx)
	if err != nil {
		return pluginsdk.Result{}, err
	}

	_, err = client.DeleteFS(row.ID)
	if err != nil {
		return pluginsdk.Result{}, fmt.Errorf(
			"deleting GP file system %q: %w", row.ID, err,
		)
	}

	return pluginsdk.Result{
		RefreshOnComplete: true,
	}, nil
}
