package plugin

import (
	"context"
	"fmt"

	"github.com/akyriako/o7k/pluginsdk"
	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/gpfs"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/obs"
)

func (p *Plugin) OBS(ctx context.Context) (*obs.ObsClient, error) {
	region, err := p.Region(ctx)
	if err != nil {
		return nil, err
	}

	credential, err := p.getCredentials(ctx)
	if err != nil {
		return nil, err
	}

	endpoint := fmt.Sprintf("https://obs.%s.otc.t-systems.com", region)

	options := []obs.Configurer{
		obs.WithRegion(region),
		obs.WithRequestContext(ctx),
	}

	if credential.SecurityToken != "" {
		options = append(options, obs.WithSecurityToken(credential.SecurityToken))
	}

	client, err := obs.New(
		credential.AccessKey,
		credential.SecretKey,
		endpoint,
		options...,
	)
	if err != nil {
		return nil, fmt.Errorf("creating OBS client: %w", err)
	}

	return client, nil
}

func (p *Plugin) GPFS(ctx context.Context) (*gpfs.Client, error) {
	region, err := p.Region(ctx)
	if err != nil {
		return nil, err
	}

	credential, err := p.getCredentials(ctx)
	if err != nil {
		return nil, err
	}

	provider, err := p.provider.Client(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting provider client: %w", err)
	}

	service, err := openstack.NewSFSV3(provider, golangsdk.EndpointOpts{
		Region: region,
	})
	if err != nil {
		return nil, fmt.Errorf("discovering GPFS endpoint: %w", err)
	}

	options := []gpfs.Configurer{
		gpfs.WithRequestContext(ctx),
	}

	if credential.SecurityToken != "" {
		options = append(options, gpfs.WithSecurityToken(credential.SecurityToken))
	}

	client, err := gpfs.New(
		credential.AccessKey,
		credential.SecretKey,
		service.Endpoint,
		options...,
	)
	if err != nil {
		return nil, fmt.Errorf("creating GPFS client: %w", err)
	}

	return client, nil
}

func (p *Plugin) CCEV3(ctx context.Context) (*golangsdk.ServiceClient, error) {
	return pluginsdk.GetServiceClient(ctx, p.provider, "cce", func(provider *golangsdk.ProviderClient, current pluginsdk.Context) (*golangsdk.ServiceClient, error) {
		return openstack.NewCCE(provider, golangsdk.EndpointOpts{Region: current.Region})
	})
}

func (p *Plugin) NetworkV2(ctx context.Context) (*golangsdk.ServiceClient, error) {
	return pluginsdk.GetServiceClient(ctx, p.provider, "network", func(provider *golangsdk.ProviderClient, current pluginsdk.Context) (*golangsdk.ServiceClient, error) {
		return openstack.NewNetworkV2(provider, golangsdk.EndpointOpts{Region: current.Region})
	})
}

func (p *Plugin) RDSV3(ctx context.Context) (*golangsdk.ServiceClient, error) {
	return pluginsdk.GetServiceClient(ctx, p.provider, "rds-v3", func(provider *golangsdk.ProviderClient, current pluginsdk.Context) (*golangsdk.ServiceClient, error) {
		return openstack.NewRDSV3(provider, golangsdk.EndpointOpts{Region: current.Region})
	})
}

func (p *Plugin) ELBV3(ctx context.Context) (*golangsdk.ServiceClient, error) {
	return pluginsdk.GetServiceClient(ctx, p.provider, "elb-v3", func(provider *golangsdk.ProviderClient, current pluginsdk.Context) (*golangsdk.ServiceClient, error) {
		return openstack.NewELBV3(provider, golangsdk.EndpointOpts{Region: current.Region})
	})
}

func (p *Plugin) SFSTurboV1(ctx context.Context) (*golangsdk.ServiceClient, error) {
	return pluginsdk.GetServiceClient(ctx, p.provider, "sfs-turbo-v1", func(provider *golangsdk.ProviderClient, current pluginsdk.Context) (*golangsdk.ServiceClient, error) {
		return openstack.NewSharedFileSystemTurboV1(provider, golangsdk.EndpointOpts{Region: current.Region})
	})
}
