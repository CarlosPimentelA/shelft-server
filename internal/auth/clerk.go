package auth

import (
	"log"
	"net/http"
	"pdf-reader/internal/service"

	"github.com/clerk/clerk-sdk-go/v2"
	clerk_http "github.com/clerk/clerk-sdk-go/v2/http"
)

func RequireAuth(next http.Handler) http.Handler {
	return clerk_http.RequireHeaderAuthorization()(next)
}

type AuthenticatedHandler func(w http.ResponseWriter, r *http.Request, userID string)

func AuthenticateHandler(userService *service.UserService, h AuthenticatedHandler) http.Handler {
	return RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		claims, _ := clerk.SessionClaimsFromContext(r.Context())

		if _, err := userService.EnsureExists(r.Context(), claims.Subject, claims.Subject); err != nil {
			log.Printf("failed to ensure user exists: clerkUserId=%s err=%v", claims.Subject, err)
			http.Error(w, "internal error", http.StatusInternalServerError)
			return
		}

		h(w, r, claims.Subject)
	}))
}
