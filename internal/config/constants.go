package config

const (
	defaultRetentionDays = 30
	minRetentionDays     = 1
	maxRetentionDays     = 365
)

const (
	envVarKanikoCacheRetention = "KANIKO_CACHE_RETENTION"
	envVarRegistryBackend      = "REGISTRY_BACKEND"
)
