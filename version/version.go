// package version creates version objects from strings
package version

import (
	"errors"

	goversion "github.com/hashicorp/go-version"
)

func NewVersion(vstring string) (*goversion.Version, error) {
	got, err := goversion.NewVersion(vstring)
	if err != nil {
		// go-version errors embed the input, which may be a secret env value
		return nil, errors.New("not a valid version")
	}
	return got, nil
}
