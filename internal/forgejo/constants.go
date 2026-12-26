package forgejo

const (
	envVarRequestTimeoutSeconds = "FORGEJO_REQUEST_TIMEOUT_SECONDS"
	envVarURL                   = "FORGEJO_URL"
	envVarOwner                 = "FORGEJO_OWNER"
	envVarUsername              = "FORGEJO_USERNAME"
	envVarPassword              = "FORGEJO_PASSWORD"
)

const (
	defaultRequestTimeoutSeconds uint = 20
	minRequestTimeoutSeconds     uint = 1
	maxRequestTimeoutSeconds     uint = 60
)

const versionTypeContainer = "container"
