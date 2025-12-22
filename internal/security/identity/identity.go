package identity

// ContextKey is a dedicated type for storing and retrieving identity
// information from the request context. Using a custom type avoids
// collisions with other context keys.
type ContextKey string

// Key is the context key under which the authenticated user's identity
// is stored by the authorization middleware.
const Key ContextKey = "auth_identity"

// Identity represents the authenticated caller.
// It is intentionally decoupled from domain models (e.g. user.UserType)
// to keep this package free of imports and avoid package cycles.
type Identity struct {
	UserID int
	Email  string
	Role   string
}
