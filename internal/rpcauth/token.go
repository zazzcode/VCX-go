package rpcauth

import (
	"context"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

// A Session says whether a session is live: not revoked, not ended.
type Session func(ctx context.Context, id string) (bool, error)

// Claims is what a verified token says of its caller.
type Claims struct {
	Subject   string
	Session   string
	Role      string
	ExpiresAt time.Time
}

// A Verifier verifies the tokens a service's callers present.
type Verifier struct {
	secret  []byte
	session Session
	now     func() time.Time
}

// NewVerifier makes a verifier on the run's secret. A nil session asks no session: the signature and the time of a
// token are then all it verifies.
func NewVerifier(secret []byte, session Session) *Verifier {
	return &Verifier{secret: secret, session: session, now: time.Now}
}

// A bearer is a token's claims as the lab writes them.
type bearer struct {
	jwt.RegisteredClaims
	SessionID string `json:"sid"`
	Role      string `json:"role"`
}

// Verify is the hardened counterpart its row of the port map names: a token is accepted only if it is signed with HS256
// by the run's secret, is in its time, and names a live session. Every other token is refused alike, Unauthenticated, and
// the reason is not told.
func (v *Verifier) Verify(ctx context.Context, token string) (*Claims, error) {
	var claims bearer
	parsed, err := jwt.NewParser(jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired(), jwt.WithTimeFunc(v.now)).
		ParseWithClaims(token, &claims, func(*jwt.Token) (any, error) { return v.secret, nil })
	if err != nil || !parsed.Valid || claims.Subject == "" {
		return nil, unauthenticated.detailed()
	}
	if v.session != nil {
		live, err := v.session(ctx, claims.SessionID)
		if err != nil || !live {
			return nil, unauthenticated.detailed()
		}
	}
	return &Claims{Subject: claims.Subject, Session: claims.SessionID, Role: claims.Role, ExpiresAt: claims.ExpiresAt.Time}, nil
}

// bearerToken is the token of a call's authorization header, "Bearer <token>", or empty.
func bearerToken(ctx context.Context) string {
	values := metadata.ValueFromIncomingContext(ctx, "authorization")
	if len(values) != 1 {
		return ""
	}
	scheme, token, _ := strings.Cut(values[0], " ")
	if !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(token)
}

// A claimsKey holds the verified claims of a call.
type claimsKey struct{}

// FromContext is what the call's verified token says of its caller.
func FromContext(ctx context.Context) (*Claims, bool) {
	claims, _ := ctx.Value(claimsKey{}).(*Claims)
	return claims, claims != nil
}

// identified verifies the caller's token where the method asks one, and puts the claims in the context. A public method
// asks none, and neither does a call the run's token marked as the system's.
func identified(ctx context.Context, v *Verifier, table Table) (context.Context, error) {
	stream := grpc.ServerTransportStreamFromContext(ctx)
	if stream == nil || v == nil {
		return nil, unauthenticated.detailed()
	}
	if rule := table[stream.Method()]; rule.Public || SystemOf(ctx) {
		return ctx, nil
	}
	claims, err := v.Verify(ctx, bearerToken(ctx))
	if err != nil {
		return nil, err
	}
	return context.WithValue(ctx, claimsKey{}, claims), nil
}

// Identity verifies the caller's token on the methods that ask one.
func Identity(v *Verifier, table Table) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, _ *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		ctx, err := identified(ctx, v, table)
		if err != nil {
			return nil, err
		}
		return handler(ctx, req)
	}
}

// IdentityStream is Identity for a stream's handler.
func IdentityStream(v *Verifier, table Table) grpc.StreamServerInterceptor {
	return func(srv any, ss grpc.ServerStream, _ *grpc.StreamServerInfo, handler grpc.StreamHandler) error {
		ctx, err := identified(ss.Context(), v, table)
		if err != nil {
			return err
		}
		return handler(srv, &wrapped{ServerStream: ss, ctx: ctx})
	}
}
