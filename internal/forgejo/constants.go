package forgejo

const (
	EnvVarRequestTimeoutSeconds = "FORGEJO_REQUEST_TIMEOUT_SECONDS"
	EnvVarURL                   = "FORGEJO_URL"
	EnvVarOwner                 = "FORGEJO_OWNER"
	EnvVarUsername              = "FORGEJO_USERNAME"
	EnvVarPassword              = "FORGEJO_PASSWORD"
)

const (
	DefaultRequestTimeoutSeconds uint = 20
	MinRequestTimeoutSeconds     uint = 1
	MaxRequestTimeoutSeconds     uint = 60
)

const (
	messagePackageOwnerMustNotBeEmpty = "package owner must not be empty"
)

const (
	messageFormatInvalidCacheVersionID           = "cache version %s has an invalid ID"
	messageFormatInvalidCacheVersionCreationTime = "cache version %s has an invalid creation time"

	messageFormatCouldNotListOwnerPackages = "could not list packages for %s"

	messageFormatCouldNotInspectCacheVersion = "could not inspect cache version %s"
	messageFormatCouldNotDeleteVersion       = "could not delete cache version %s"

	messageFormatRegistryReturnedInvalidCacheVersion        = "registry returned an invalid cache version for %s"
	messageFormatRegistryReturnedVersionWithMismatchingName = "registry returned a cache version with a mismatching name for %s"
	messageFormatRegistryReturnedVersionWithMismatchingTag  = "registry returned a cache version with a mismatching tag for %s"
)

const (
	queryParameterLimit = "limit"
	queryParameterPage  = "page"
	queryParameterQ     = "q"
	queryParameterType  = "type"
)

const (
	pageSize = 50
)

const versionTypeContainer = "container"

const apiBasePath = "/api/v1"

const (
	pathSegmentPackages = "packages"
)
