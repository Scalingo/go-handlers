package handlers

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAuthMiddleware(t *testing.T) {
	tests := map[string]struct {
		authorization  string
		expectedStatus int
		expectedError  string
	}{
		"valid credentials": {
			authorization:  "Basic " + base64.StdEncoding.EncodeToString([]byte("user:password")),
			expectedStatus: http.StatusOK,
		},
		"wrong credentials": {
			authorization:  "Basic " + base64.StdEncoding.EncodeToString([]byte("user:wrong")),
			expectedStatus: http.StatusUnauthorized,
		},
		"no authorization header": {
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "no authentication provided",
		},
		"header without space": {
			authorization:  "Basic",
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "invalid basic authentication header",
		},
		"credentials without colon": {
			authorization:  "Basic " + base64.StdEncoding.EncodeToString([]byte("user")),
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "invalid basic authentication header",
		},
		"invalid base64": {
			authorization:  "Basic not-base64!",
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "invalid basic authentication header",
		},
		"not a basic scheme": {
			authorization:  "Bearer " + base64.StdEncoding.EncodeToString([]byte("user:password")),
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "invalid basic authentication header",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil)
			if test.authorization != "" {
				req.Header.Set("Authorization", test.authorization)
			}
			res := httptest.NewRecorder()

			handler := AuthMiddleware(func(user, password string) bool {
				return user == "user" && password == "password"
			})(func(w http.ResponseWriter, r *http.Request, vars map[string]string) error {
				w.WriteHeader(http.StatusOK)
				return nil
			})

			err := handler(res, req, nil)

			if test.expectedError != "" {
				require.EqualError(t, err, test.expectedError)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, test.expectedStatus, res.Code)
		})
	}
}
