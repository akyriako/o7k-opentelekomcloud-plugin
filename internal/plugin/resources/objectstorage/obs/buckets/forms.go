package buckets

import (
	"context"
	"fmt"
	"strings"

	"github.com/akyriako/o7k/pluginsdk"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/obs"
)

const createBucketFormID = "create-bucket"

func (r *Resource) create(ctx context.Context) (pluginsdk.Result, error) {
	return pluginsdk.Result{
		Form: &pluginsdk.Form{
			ID:    createBucketFormID,
			Title: "Create OBS Bucket",
			Fields: []pluginsdk.FormField{
				{
					Key:   "name",
					Title: "Bucket Name",
					Type:  pluginsdk.FormFieldInput,
				},
				{
					Key:    "storage_class",
					Title:  "Storage Class",
					Type:   pluginsdk.FormFieldSelect,
					Values: []string{string(obs.StorageClassStandard)},
					Options: []pluginsdk.FormOption{
						{Label: "Standard", Value: string(obs.StorageClassStandard)},
						{Label: "Warm", Value: string(obs.StorageClassWarm)},
						{Label: "Cold", Value: string(obs.StorageClassCold)},
					},
				},
				{
					Key:    "acl",
					Title:  "Access Control",
					Type:   pluginsdk.FormFieldSelect,
					Values: []string{string(obs.AclPrivate)},
					Options: []pluginsdk.FormOption{
						{Label: "Private", Value: string(obs.AclPrivate)},
						{Label: "Public Read", Value: string(obs.AclPublicRead)},
						{Label: "Public Read/Write", Value: string(obs.AclPublicReadWrite)},
					},
				},
				{
					Key:    "bucket_type",
					Title:  "Bucket Type",
					Type:   pluginsdk.FormFieldSelect,
					Values: []string{"object"},
					Options: []pluginsdk.FormOption{
						{Label: "Object Storage", Value: "object"},
						{Label: "Parallel File System", Value: "filesystem"},
					},
				},
				{
					Key:    "object_lock",
					Title:  "Enable Object Lock",
					Type:   pluginsdk.FormFieldConfirm,
					Values: []string{"false"},
				},
			},
		},
	}, nil
}

func (r *Resource) Submit(ctx context.Context, formID string, values pluginsdk.FormValues) (pluginsdk.Result, error) {
	switch formID {
	case createBucketFormID:
		return r.createBucket(ctx, values)
	default:
		return pluginsdk.Result{}, fmt.Errorf("unknown form %q", formID)
	}
}

func (r *Resource) createBucket(ctx context.Context, values pluginsdk.FormValues) (pluginsdk.Result, error) {
	name := strings.TrimSpace(values.GetString("name"))
	if name == "" {
		return pluginsdk.Result{}, fmt.Errorf("bucket name is required")
	}

	region, err := r.plugin.Region(ctx)
	if err != nil {
		return pluginsdk.Result{}, err
	}

	client, err := r.plugin.OBS(ctx)
	if err != nil {
		return pluginsdk.Result{}, err
	}

	_, err = client.CreateBucket(&obs.CreateBucketInput{
		Bucket: name,
		BucketLocation: obs.BucketLocation{
			Location: region,
		},
		ACL:               obs.AclType(values.GetString("acl")),
		StorageClass:      obs.StorageClassType(values.GetString("storage_class")),
		IsFSFileInterface: values.GetString("bucket_type") == "filesystem",
		ObjectLockEnabled: values.GetString("object_lock") == "true",
	})
	if err != nil {
		return pluginsdk.Result{}, fmt.Errorf(
			"creating OBS bucket %q: %w", name, err,
		)
	}

	return pluginsdk.Result{
		RefreshOnComplete: true,
	}, nil
}
