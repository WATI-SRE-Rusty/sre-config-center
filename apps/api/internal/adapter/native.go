package adapter

type NativeConfig struct {
	Enabled bool
	NFSRoot string
}

func NewNativeRegistry(config NativeConfig) *Registry {
	if !config.Enabled {
		return NewRegistry(nil)
	}
	secretClient := NewMemorySecretClient()
	cloudRunClient := NewMemoryCloudRunClient()
	kubeClient := NewMemoryKubernetesSecretClient()
	return NewRegistry(map[string]Connector{
		"helm_values":           &HelmValuesConnector{},
		"cloud_run_envs":        &CloudRunEnvsConnector{Client: cloudRunClient},
		"cloud_run_envs_secret": &CloudRunSecretEnvConnector{CloudRun: cloudRunClient, Secrets: secretClient},
		"secret_manager_secret": &SecretManagerConnector{Client: secretClient},
		"kubernetes_secret":     &KubernetesSecretConnector{Client: kubeClient},
		"nfs_file":              &NFSFileConnector{DefaultRoot: config.NFSRoot},
	})
}
