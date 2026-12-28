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
	messageFormatInvalidNextPageLinkPageNumber = "next-page link %s has an invalid page number"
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
