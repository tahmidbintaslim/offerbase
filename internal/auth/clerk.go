package auth

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
)

// Clerk verifies Clerk session tokens (RS256 JWTs) against the instance's public JWKS.
// Docs: https://clerk.com/docs/backend-requests/manual-jwt
type Clerk struct {
	Issuer            string   // e.g. https://wired-moth-4543.clerk.accounts.dev
	AuthorizedParties []string // allowed azp origins; empty skips the check
	HTTP              *http.Client
	Now               func() time.Time

	mu      sync.Mutex
	keys    map[string]*rsa.PublicKey
	fetched time.Time
}

// IssuerFromPublishableKey decodes "pk_(test|live)_<base64(host$)>" into https://host.
func IssuerFromPublishableKey(pk string) (string, error) {
	enc, ok := strings.CutPrefix(pk, "pk_test_")
	if !ok {
		if enc, ok = strings.CutPrefix(pk, "pk_live_"); !ok {
			return "", errors.New("clerk: publishable key must start with pk_test_ or pk_live_")
		}
	}
	raw, err := base64.RawStdEncoding.DecodeString(strings.TrimRight(enc, "="))
	host, found := strings.CutSuffix(string(raw), "$")
	if err != nil || !found || host == "" || strings.ContainsAny(host, "/ ") {
		return "", errors.New("clerk: malformed publishable key")
	}
	return "https://" + host, nil
}

type clerkClaims struct {
	Sub   string  `json:"sub"`
	Iss   string  `json:"iss"`
	Azp   string  `json:"azp"`
	Exp   float64 `json:"exp"`
	Nbf   float64 `json:"nbf"`
	Email string  `json:"email"`
}

const clockSkew = 5 * time.Second

// Verify checks signature, issuer, time window and azp, and returns the claims.
func (c *Clerk) Verify(ctx context.Context, token string) (clerkClaims, error) {
	var cl clerkClaims
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return cl, errors.New("clerk: malformed token")
	}
	var hdr struct{ Alg, Kid string }
	if err := decodeSegment(parts[0], &hdr); err != nil || hdr.Alg != "RS256" || hdr.Kid == "" {
		return cl, errors.New("clerk: unsupported token header")
	}
	key, err := c.key(ctx, hdr.Kid)
	if err != nil {
		return cl, err
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return cl, errors.New("clerk: bad signature encoding")
	}
	sum := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if err := rsa.VerifyPKCS1v15(key, crypto.SHA256, sum[:], sig); err != nil {
		return cl, errors.New("clerk: bad signature")
	}
	if err := decodeSegment(parts[1], &cl); err != nil {
		return cl, errors.New("clerk: bad claims")
	}
	now := c.now()
	switch {
	case cl.Iss != c.Issuer:
		return cl, errors.New("clerk: wrong issuer")
	case cl.Sub == "":
		return cl, errors.New("clerk: missing subject")
	case now.After(time.Unix(int64(cl.Exp), 0).Add(clockSkew)):
		return cl, errors.New("clerk: token expired")
	case cl.Nbf != 0 && now.Add(clockSkew).Before(time.Unix(int64(cl.Nbf), 0)):
		return cl, errors.New("clerk: token not yet valid")
	case len(c.AuthorizedParties) > 0 && cl.Azp != "" && !slices.Contains(c.AuthorizedParties, cl.Azp):
		return cl, errors.New("clerk: unauthorized party")
	}
	return cl, nil
}

func (c *Clerk) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

func decodeSegment(seg string, v any) error {
	b, err := base64.RawURLEncoding.DecodeString(seg)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, v)
}

// key returns the signing key for kid, refetching the JWKS at most once a minute on a miss (key rotation).
func (c *Clerk) key(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if k, ok := c.keys[kid]; ok {
		return k, nil
	}
	// Throttle on the last attempt, failed or not, so a JWKS outage doesn't trigger a fetch per request.
	if time.Since(c.fetched) < time.Minute {
		return nil, errors.New("clerk: unknown signing key")
	}
	keys, err := c.fetchJWKS(ctx)
	c.fetched = time.Now()
	if err != nil {
		return nil, err
	}
	c.keys = keys
	if k, ok := keys[kid]; ok {
		return k, nil
	}
	return nil, errors.New("clerk: unknown signing key")
}

func (c *Clerk) fetchJWKS(ctx context.Context) (map[string]*rsa.PublicKey, error) {
	client := c.HTTP
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	req, err := http.NewRequestWithContext(ctx, "GET", c.Issuer+"/.well-known/jwks.json", nil)
	if err != nil {
		return nil, err
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("clerk: fetch jwks: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("clerk: fetch jwks: status %d", res.StatusCode)
	}
	var set struct {
		Keys []struct{ Kty, Kid, N, E string } `json:"keys"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(nil, res.Body, 1<<20)).Decode(&set); err != nil {
		return nil, fmt.Errorf("clerk: decode jwks: %w", err)
	}
	keys := map[string]*rsa.PublicKey{}
	for _, k := range set.Keys {
		n, err1 := base64.RawURLEncoding.DecodeString(k.N)
		e, err2 := base64.RawURLEncoding.DecodeString(k.E)
		if k.Kty != "RSA" || err1 != nil || err2 != nil || len(e) > 4 {
			continue
		}
		keys[k.Kid] = &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: int(new(big.Int).SetBytes(e).Int64())}
	}
	return keys, nil
}
