package authorization

import (
	"context"
	"net/http"

	"todo/internal/modules/auth/authentication"
	"todo/internal/security/identity"
	"todo/internal/shared"
)

func AuthorizationMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")

		if token == "" {
			shared.WriteJSON(w, http.StatusUnauthorized, shared.NewAPIError("unauthorized", "Unauthorized access", nil))
			return
		}

		claims, err := authentication.VerifyToken(token)

		if err != nil {
			shared.WriteJSON(w, http.StatusUnauthorized, shared.NewAPIError("unauthorized", "Unauthorized access", nil))
			return
		}

		id := identity.Identity{
			UserID: claims.UserId,
			Email:  claims.Email,
			Role:   claims.Type,
		}

		ctx := context.WithValue(r.Context(), identity.Key, id)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
