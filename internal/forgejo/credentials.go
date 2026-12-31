package forgejo

type credentials struct {
	username string
	password string
}

func newCredentials(username, password string) credentials {
	return credentials{
		username: username,
		password: password,
	}
}
