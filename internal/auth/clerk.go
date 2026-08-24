package auth

import (
	"net/http"

	"github.com/clerk/clerk-sdk-go/v2"
	clerk_http "github.com/clerk/clerk-sdk-go/v2/http"
)

// Exige un JWT valido
func RequireAuth(next http.Handler) http.Handler {
	return clerk_http.RequireHeaderAuthorization()(next)
}

// Handler protegido que recibe el user_id sin tener que extraerlo del context
type AuthenticatedHandler func(w http.ResponseWriter, r *http.Request, userID string)

func AuthenticateHandler(h AuthenticatedHandler) http.Handler {
	return RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, _ := clerk.SessionClaimsFromContext(r.Context())
		h(w, r, claims.Subject)
	}))
}
