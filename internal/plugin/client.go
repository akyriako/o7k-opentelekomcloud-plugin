package plugin

import (
	"context"
	"fmt"
	"os"

	"github.com/akyriako/o7k/pluginsdk"
	golangsdk "github.com/opentelekomcloud/gophertelekomcloud"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack"
	"github.com/opentelekomcloud/gophertelekomcloud/openstack/identity/v3/credentials"
	"gopkg.in/yaml.v3"
)

func newClient(host pluginsdk.Host) *pluginsdk.ClientProvider[*golangsdk.ProviderClient] {
	return pluginsdk.NewClientProvider(host, connectClient)
}

func loadCloud(current pluginsdk.Context) (*openstack.Cloud, error) {
	data, err := os.ReadFile(current.CloudsPath)
	if err != nil {
		return nil, fmt.Errorf("reading clouds.yaml %q: %w", current.CloudsPath, err)
	}

	var config openstack.Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("parsing clouds.yaml %q: %w", current.CloudsPath, err)
	}

	cloud, ok := config.Clouds[current.Cloud]
	if !ok {
		return nil, fmt.Errorf("cloud %q not found in %q", current.Cloud, current.CloudsPath)
	}

	if current.Region != "" {
		cloud.RegionName = current.Region
	}

	return &cloud, nil
}

func connectClient(_ context.Context, current pluginsdk.Context) (*golangsdk.ProviderClient, error) {
	cloud, err := loadCloud(current)
	if err != nil {
		return nil, err
	}

	provider, err := openstack.AuthenticatedClientFromCloud(cloud)
	if err != nil {
		return nil, fmt.Errorf("authenticating cloud %q: %w", current.Cloud, err)
	}

	return provider, nil
}

func (p *Plugin) getCredentials(ctx context.Context) (*credentials.TemporaryCredential, error) {
	current, err := p.host.Context(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting current context: %w", err)
	}

	cloud, err := loadCloud(current)
	if err != nil {
		return nil, err
	}

	if cloud.AuthInfo.AccessKey != "" && cloud.AuthInfo.SecretKey != "" {
		return &credentials.TemporaryCredential{
			AccessKey:     cloud.AuthInfo.AccessKey,
			SecretKey:     cloud.AuthInfo.SecretKey,
			SecurityToken: cloud.AuthInfo.SecurityToken,
		}, nil
	}

	provider, err := p.provider.Client(ctx)
	if err != nil {
		return nil, fmt.Errorf("getting provider client: %w", err)
	}

	identity, err := openstack.NewIdentityV3(provider, golangsdk.EndpointOpts{})
	if err != nil {
		return nil, fmt.Errorf("creating identity client: %w", err)
	}

	credential, err := credentials.CreateTemporary(identity, credentials.CreateTemporaryOpts{
		Methods: []string{"token"},
		Token:   provider.TokenID,
	}).Extract()
	if err != nil {
		return nil, fmt.Errorf("creating temporary credentials: %w", err)
	}

	return credential, nil
}

func (p *Plugin) Region(ctx context.Context) (string, error) {
	current, err := p.host.Context(ctx)
	if err != nil {
		return "", fmt.Errorf("getting current context: %w", err)
	}

	cloud, err := loadCloud(current)
	if err != nil {
		return "", err
	}

	if cloud.RegionName == "" {
		return "eu-de", nil
	}

	return cloud.RegionName, nil
}

func (p *Plugin) DCSV2(ctx context.Context) (*golangsdk.ServiceClient, error) {
	return pluginsdk.GetServiceClient(ctx, p.provider, "dcs-v2", func(provider *golangsdk.ProviderClient, current pluginsdk.Context) (*golangsdk.ServiceClient, error) {
		return openstack.NewDCSServiceV2(provider, golangsdk.EndpointOpts{Region: current.Region})
	})
}
