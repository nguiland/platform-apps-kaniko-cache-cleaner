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
	linkRelationNext = "next"
)

const (
	messagePackageOwnerMustNotBeEmpty = "package owner must not be empty"

	messageCouldNotBuildRegistryPaginationPath = "could not build registry pagination path"
	messageCouldNotReadRegistryPaginationLink  = "could not read registry pagination link"
)

const (
	messageFormatInvalidCacheVersionID           = "cache version %s has an invalid ID"
	messageFormatInvalidCacheVersionCreationTime = "cache version %s has an invalid creation time"

	messageFormatCouldNotListOwnerPackages     = "could not list packages for %s"
	messageFormatInvalidNextPageLinkPageNumber = "next-page link %s has an invalid page number"

	messageFormatCouldNotInspectCacheVersion = "could not inspect cache version %s"
	messageFormatCouldNotDeleteVersion       = "could not delete cache version %s"

	messageFormatRegistryReturnedInvalidCacheVersion        = "registry returned an invalid cache version for %s"
	messageFormatRegistryReturnedVersionWithMismatchingName = "registry returned a cache version with a mismatching name for %s"
	messageFormatRegistryReturnedVersionWithMismatchingTag  = "registry returned a cache version with a mismatching tag for %s"
	messageFormatRegistryReturnedInvalidHeaderValue         = "registry returned an invalid value for the %s header: %s"
	messageFormatRegistryReturnedNegativeHeaderValue        = "registry returned a negative value for %s: %d"

	messageFormatRegistryPaginationNextPageLinkPointsToWrongPage = "registry pagination link points to page %d after page %d"

	messageFormatRegistryReportedCacheVersionsButPageIsEmpty = "registry reported %d cache versions but page %d is empty"
)

const (
	queryParameterLimit = "limit"
	queryParameterPage  = "page"
	queryParameterQ     = "q"
	queryParameterType  = "type"
)

const (
	headerNameLink        = "Link"
	headerNameXTotalCount = "X-Total-Count"
)

const (
	linkParameterRelation = "rel"
)

const (
	pageSize = 50
)

const versionTypeContainer = "container"

const apiBasePath = "/api/v1"

const (
	pathSegmentPackages = "packages"
)
