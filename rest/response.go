package rest

import (
	"io"
	"net/http"

	"github.com/pkg/errors"

	"github.com/pulumi/pulumi/sdk/v3/go/common/util/logging"
)

var (
	validStatusCodesForCreate  = []int{http.StatusOK, http.StatusCreated, http.StatusAccepted, http.StatusNoContent}
	validStatusCodesForDelete  = []int{http.StatusOK, http.StatusAccepted, http.StatusNoContent}
	validStatusCodesForInvokes = []int{http.StatusOK, http.StatusCreated, http.StatusAccepted, http.StatusNoContent}
	validStatusCodesForUpdate  = []int{http.StatusOK, http.StatusAccepted, http.StatusNoContent}
)

// failedResponseError returns an error with the status and the body of an
// unsuccessful response, and closes the body.
func failedResponseError(httpResp *http.Response) error {
	defer httpResp.Body.Close()

	body, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return errors.Wrapf(err, "http request failed (status: %s) and the error response could not be read", httpResp.Status)
	}

	return errors.Errorf("http request failed (status: %s): %s", httpResp.Status, string(body))
}

// tryPluckingProp does a shallow search for a prop in a map.
// In other words, this only looks for the prop in top-level
// properties and does not go deeper than that.
// If found, returns the value of the prop as well as
// the name of the top-level prop that contained it.
func tryPluckingProp(searchProp string, outputsMap map[string]interface{}) (interface{}, string, bool) {
	var propValue interface{}
	var ok bool

	for k, v := range outputsMap {
		switch prop := v.(type) {
		case map[string]interface{}:
			propValue, ok = prop[searchProp]
			if ok {
				logging.V(3).Infof("found prop %s with value %v in %s", searchProp, propValue, k)
				return propValue, k, ok
			}
		case string:
			// Do nothing.
		default:
			// Do nothing.
		}
	}

	return nil, "", false
}
