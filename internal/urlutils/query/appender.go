package urlutils

import (
	"net/url"

	"github.com/nguiland/go-libs-commons/stringutils"
)

type ParamAppender func(path, name, value string) (string, error)

func AppendParam(path, name, value string) (string, error) {
	parsedPath, err := url.Parse(path)
	if err != nil {
		return stringutils.Empty, err
	}
	query := parsedPath.Query()
	query.Set(name, value)
	parsedPath.RawQuery = query.Encode()
	return parsedPath.String(), nil
}
