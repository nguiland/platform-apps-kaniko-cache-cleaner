package config

const (
	DefaultRetentionDays = 30
	MinRetentionDays     = 1
	MaxRetentionDays     = 365
)

const (
	EnvVarKanikoCacheRetention = "KANIKO_CACHE_RETENTION"
	EnvVarRegistryBackend      = "REGISTRY_BACKEND"
)

const (
	BackendForgejo = "forgejo"
)
