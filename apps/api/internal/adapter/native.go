package adapter

import "context"

type NativeConfig struct {
	Enabled bool
	NFSRoot string
	Clients NativeClients
}

type NativeClients struct {
	CloudRun      CloudRunClient
	SecretManager SecretManagerClient
	Kubernetes    KubernetesSecretClient
}

func NewNativeRegistry(config NativeConfig) *Registry {
	if !config.Enabled {
		return NewRegistry(nil)
	}
	cloudRun := Connector(&UnconfiguredConnector{SourceType: "cloud_run_envs"})
	if config.Clients.CloudRun != nil {
		cloudRun = &CloudRunEnvsConnector{Client: config.Clients.CloudRun}
	}
	cloudRunSecret := Connector(&UnconfiguredConnector{SourceType: "cloud_run_envs_secret"})
	if config.Clients.CloudRun != nil && config.Clients.SecretManager != nil {
		cloudRunSecret = &CloudRunSecretEnvConnector{CloudRun: config.Clients.CloudRun, Secrets: config.Clients.SecretManager}
	}
	secretManager := Connector(&UnconfiguredConnector{SourceType: "secret_manager_secret"})
	if config.Clients.SecretManager != nil {
		secretManager = &SecretManagerConnector{Client: config.Clients.SecretManager}
	}
	kubernetes := Connector(&UnconfiguredConnector{SourceType: "kubernetes_secret"})
	if config.Clients.Kubernetes != nil {
		kubernetes = &KubernetesSecretConnector{Client: config.Clients.Kubernetes}
	}
	return NewRegistry(map[string]Connector{
		"helm_values":           &HelmValuesConnector{},
		"cloud_run_envs":        cloudRun,
		"cloud_run_envs_secret": cloudRunSecret,
		"secret_manager_secret": secretManager,
		"kubernetes_secret":     kubernetes,
		"nfs_file":              &NFSFileConnector{DefaultRoot: config.NFSRoot},
	})
}

type UnconfiguredConnector struct {
	SourceType string
}

func (c *UnconfiguredConnector) Read(context.Context, SourceRef, FragmentRef) (ReadResult, error) {
	return ReadResult{}, ErrConnectorUnavailable
}

func (c *UnconfiguredConnector) ResolveSecret(context.Context, SourceRef, FragmentRef, map[string]any) (string, error) {
	return "", ErrConnectorUnavailable
}

func (c *UnconfiguredConnector) Validate(context.Context, SourceRef, FragmentRef, Draft) error {
	return ErrConnectorUnavailable
}

func (c *UnconfiguredConnector) Backup(context.Context, SourceRef) (string, error) {
	return "", ErrConnectorUnavailable
}

func (c *UnconfiguredConnector) Apply(context.Context, SourceRef, FragmentRef, Draft) (string, error) {
	return "", ErrConnectorUnavailable
}
