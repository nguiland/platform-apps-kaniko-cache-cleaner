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

const versionTypeContainer = "container"
