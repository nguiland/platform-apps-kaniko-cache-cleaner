package config

const (
	DefaultRetentionDays = 30
	MinRetentionDays     = 1
	MaxRetentionDays     = 365
)

const (
	EnvVarKanikoCacheRetentionDays = "KANIKO_CACHE_RETENTION_DAYS"
	EnvVarRegistryBackend          = "REGISTRY_BACKEND"
)

const (
	BackendForgejo = "forgejo"
)

const (
	CacheName = "kaniko-cache"
	CachePath = "/" + CacheName
)
