package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

const invalidAuthError = "invalid auth"

func AuthMiddleware(check func(user, password string) bool) MiddlewareFunc {
	return MiddlewareFunc(func(handler HandlerFunc) HandlerFunc {
		return func(res http.ResponseWriter, req *http.Request, vars map[string]string) error {
			auth := req.Header.Get("Authorization")
			if auth == "" {
				res.WriteHeader(401)
				return errors.New("no authentication provided")
			}

			httpUser, httpPassword, ok := req.BasicAuth()
			if !ok {
				res.WriteHeader(401)
				return errors.New("invalid basic authentication header")
			}

			if !check(httpUser, httpPassword) {
				res.WriteHeader(401)
				if req.Header.Get("Content-Type") == "application/json" {
					_ = json.NewEncoder(res).Encode(&(map[string]string{"error": invalidAuthError}))
				} else {
					_, _ = fmt.Fprintln(res, invalidAuthError)
				}
				return nil
			}
			return handler(res, req, vars)
		}
	})
}
