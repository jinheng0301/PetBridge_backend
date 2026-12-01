package service

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/jinheng0301/petbridge/internal/model"
)

// AuthService implements login, refresh rotation and logout.
type AuthService struct {
	users      UserStore
	identities IdentityStore
	tokens     RefreshTokenStore
	tx         TxRunner
	issuer     *Issuer
	refreshTTL time.Duration
	reuseGrace time.Duration
	now        func() time.Time // tests replace it with a fake clock
	devices    DeviceStore      // optional: logout stops pushes to the device
	deletion   Finalizer        // optional: finishes expired deletions at login (B7b spec 5.4)
}

// Finalizer finishes an account whose deletion grace period is over; false
// means it was not due. *DeletionService satisfies it.
type Finalizer interface {
	Finalize(ctx context.Context, userID string) (bool, error)
}

// WithDeletion makes login and refresh finish expired deletions instead of
// waiting for the worker's scan.
func (s *AuthService) WithDeletion(f Finalizer) *AuthService {
	s.deletion = f
	return s
}

// finishDeletion finalizes userID if its deletion is due. It reports whether
// the account is gone now.
func (s *AuthService) finishDeletion(ctx context.Context, userID, status string) (bool, error) {
	if s.deletion == nil || (status != "pending_deletion" && status != "deleted") {
		return false, nil
	}
	return s.deletion.Finalize(ctx, userID)
}

// RefreshReuseGrace is how long a just-rotated refresh token may be presented
// again without counting as theft (backend TRD 7.1, v1.8). It covers a client
// that never received or never stored the rotation's response: the server had
// already rotated, so the client still holds the previous token.
const RefreshReuseGrace = 60 * time.Second

func NewAuthService(users UserStore, identities IdentityStore, tokens RefreshTokenStore, tx TxRunner,
	iss *Issuer, refreshTTL time.Duration) *AuthService {
	return &AuthService{users: users, identities: identities, tokens: tokens, tx: tx,
		issuer: iss, refreshTTL: refreshTTL, reuseGrace: RefreshReuseGrace, now: time.Now}
}

// LoginWithIdentity is LoginWithEmailHash without an email.
func (s *AuthService) LoginWithIdentity(ctx context.Context, provider, subject, deviceID string) (model.LoginResult, error) {
	return s.LoginWithEmailHash(ctx, provider, subject, "", deviceID)
}

// LoginWithEmailHash finds or creates the user behind (provider, subject) and
// starts a new refresh-token family. Login only creates a bare users row;
// profile, room and codes come from onboarding. A non-empty emailHash (of a
// verified email) replaces the stored one; "" keeps it (B8a spec 5.2).
func (s *AuthService) LoginWithEmailHash(ctx context.Context, provider, subject, emailHash, deviceID string) (model.LoginResult, error) {
	userID, err := s.findOrCreateUser(ctx, provider, subject)
	if err != nil {
		return model.LoginResult{}, err
	}
	status, onboarded, err := s.users.State(ctx, userID)
	if err != nil {
		return model.LoginResult{}, err
	}
	if _, err := s.finishDeletion(ctx, userID, status); err != nil {
		return model.LoginResult{}, err
	}
	// Read again even when this call finished nothing: another run (the
	// worker's scan) may have just finished the account. Then the sign-in was
	// deleted with it and this is a new user.
	if s.deletion != nil && (status == "pending_deletion" || status == "deleted") {
		if userID, err = s.findOrCreateUser(ctx, provider, subject); err != nil {
			return model.LoginResult{}, err
		}
		if status, onboarded, err = s.users.State(ctx, userID); err != nil {
			return model.LoginResult{}, err
		}
	}
	if status != "active" && status != "pending_deletion" {
		return model.LoginResult{}, ErrAccountDisabled
	}
	// Only matching a deletion request depends on it, so a failure does not stop the sign-in.
	if emailHash != "" {
		if err := s.identities.SetEmailHash(ctx, provider, subject, emailHash); err != nil {
			slog.Warn("login: storing the email hash failed", "err", err.Error())
		}
	}
	raw, _, err := s.insertRefresh(ctx, userID, deviceID, nil)
	if err != nil {
		return model.LoginResult{}, err
	}
	// The phone may have been another account's: stop that account's pushes
	// to it even if this one never registers the device (B7a spec 3).
	if s.devices != nil && deviceID != "" {
		if err := s.devices.ReleaseInstall(ctx, userID, deviceID); err != nil {
			slog.Warn("login: releasing the device from another account failed", "err", err.Error())
		}
	}
	return s.resultWithState(ctx, userID, onboarded, raw)
}

// resultWithState is result plus the account state (B7b spec 5.4).
func (s *AuthService) resultWithState(ctx context.Context, userID string, onboarded bool, raw string) (model.LoginResult, error) {
	res, err := s.result(userID, onboarded, raw)
	if err != nil {
		return res, err
	}
	acct, err := s.users.Account(ctx, userID)
	if err != nil {
		return model.LoginResult{}, err
	}
	res.AccountState, res.DeleteAfter = acct.Status, acct.DeleteAfter
	return res, nil
}

// errLostRace aborts the creating transaction when another login created the
// same identity first.
var errLostRace = errors.New("identity created concurrently")

func (s *AuthService) findOrCreateUser(ctx context.Context, provider, subject string) (string, error) {
	id, err := s.identities.FindUserID(ctx, provider, subject)
	if err == nil {
		return id, nil
	}
	if !errors.Is(err, model.ErrNotFound) {
		return "", err
	}
	err = s.tx.WithTx(ctx, func(ctx context.Context) error {
		uid, err := s.users.CreateEmpty(ctx)
		if err != nil {
			return err
		}
		if err := s.identities.Create(ctx, provider, subject, uid); err != nil {
			if errors.Is(err, model.ErrAlreadyExists) {
				return errLostRace
			}
			return err
		}
		id = uid
		return nil
	})
	if errors.Is(err, errLostRace) { // the empty user was rolled back; use the winner's user
		return s.identities.FindUserID(ctx, provider, subject)
	}
	if err != nil {
		return "", err
	}
	return id, nil
}

// insertRefresh stores a new refresh token (hash only). family nil starts a
// new family. It returns the raw token and the new row id.
func (s *AuthService) insertRefresh(ctx context.Context, userID, deviceID string, family *string) (raw, id string, err error) {
	raw, hash, err := NewRefreshToken()
	if err != nil {
		return "", "", err
	}
	id, err = s.tokens.Insert(ctx, userID, hash, deviceID, s.now().Add(s.refreshTTL), family)
	return raw, id, err
}

func (s *AuthService) result(userID string, onboarded bool, rawRefresh string) (model.LoginResult, error) {
	access, err := s.issuer.Sign(userID)
	if err != nil {
		return model.LoginResult{}, err
	}
	return model.LoginResult{
		Tokens:    model.Tokens{AccessToken: access, RefreshToken: rawRefresh, ExpiresIn: int(s.issuer.TTL().Seconds())},
		UserID:    userID,
		Onboarded: onboarded,
	}, nil
}

// Refresh rotates a refresh token. Presenting an already-revoked token is
// treated as theft and revokes the whole family, except within reuseGrace of
// its rotation while the family is still live: that is a client retrying a
// rotation it never received, and it gets a new pair, every other live token
// of the family being revoked so that only one stays usable.
func (s *AuthService) Refresh(ctx context.Context, rawRefresh string) (model.LoginResult, error) {
	hash := HashRefreshToken(rawRefresh)
	now := s.now()

	var (
		userID, raw string
		onboarded   bool
		pending     bool  // the account is in its deletion grace period
		family      string
		outcome     error // returned after a successful commit (the revocation must persist)
	)
	err := s.tx.WithTx(ctx, func(ctx context.Context) error {
		old, err := s.tokens.Rotate(ctx, hash, now)
		if errors.Is(err, model.ErrNotFound) {
			var retry bool
			old, retry, outcome, err = s.refreshLoser(ctx, hash, now)
			if err != nil || !retry {
				return err
			}
		} else if err != nil {
			return err
		}

		status, ob, err := s.users.State(ctx, old.UserID)
		if err != nil {
			return err
		}
		pending, family = status == "pending_deletion", old.FamilyID
		if status != "active" && !pending {
			if err := s.tokens.RevokeFamily(ctx, old.FamilyID, now); err != nil {
				return err
			}
			outcome = ErrAccountDisabled
			return nil
		}

		dev := ""
		if old.DeviceID != nil {
			dev = *old.DeviceID
		}
		newRaw, newID, err := s.insertRefresh(ctx, old.UserID, dev, &old.FamilyID)
		if err != nil {
			return err
		}
		if err := s.tokens.SetReplacedBy(ctx, old.ID, newID); err != nil {
			return err
		}
		userID, onboarded, raw = old.UserID, ob, newRaw
		return nil
	})
	if err != nil {
		return model.LoginResult{}, err
	}
	if outcome != nil {
		return model.LoginResult{}, outcome
	}
	if pending {
		// Past the deadline the account ends now. Re-read rather than trust
		// Finalize's answer: another run may have finished it meanwhile.
		if _, err := s.finishDeletion(ctx, userID, "pending_deletion"); err != nil {
			return model.LoginResult{}, err
		}
		status, _, err := s.users.State(ctx, userID)
		if err != nil {
			return model.LoginResult{}, err
		}
		if status != "active" && status != "pending_deletion" {
			// The token just issued may have outlived the cleanup; revoke its family.
			if err := s.tokens.RevokeFamily(ctx, family, s.now()); err != nil {
				return model.LoginResult{}, err
			}
			return model.LoginResult{}, ErrAccountDisabled
		}
	}
	return s.resultWithState(ctx, userID, onboarded, raw)
}

// refreshLoser handles a token that could not be rotated. retry reports a
// grace-window retry: the family's live tokens are already revoked and the
// caller issues a new one in old's place. Otherwise outcome is the error to
// report after commit; err is non-nil only when the transaction must roll back.
func (s *AuthService) refreshLoser(ctx context.Context, hash string, now time.Time) (
	old model.RotatedRefreshToken, retry bool, outcome, err error) {
	st, err := s.tokens.LockByHash(ctx, hash)
	if errors.Is(err, model.ErrNotFound) {
		return old, false, ErrRefreshInvalid, nil
	}
	if err != nil {
		return old, false, nil, err
	}
	if st.RevokedAt == nil { // exists, not revoked: it must have expired
		return old, false, ErrRefreshInvalid, nil
	}
	if st.ReplacedBy != nil && now.Sub(*st.RevokedAt) <= s.reuseGrace && st.ExpiresAt.After(now) {
		// Checked after the row lock, so a retry that committed meanwhile is seen.
		live, err := s.tokens.FamilyHasLive(ctx, st.FamilyID, now)
		if err != nil {
			return old, false, nil, err
		}
		if live {
			if err := s.tokens.RevokeFamily(ctx, st.FamilyID, now); err != nil {
				return old, false, nil, err
			}
			return st.RotatedRefreshToken, true, nil, nil
		}
	}
	if err := s.tokens.RevokeFamily(ctx, st.FamilyID, now); err != nil {
		return old, false, nil, err
	}
	return old, false, ErrRefreshReused, nil
}

// Logout revokes the whole family of the given refresh token. It is
// idempotent and succeeds for unknown tokens. With WithDevices it then stops
// pushes to the device the token was issued on; that step only logs on failure.
func (s *AuthService) Logout(ctx context.Context, rawRefresh string) error {
	hash := HashRefreshToken(rawRefresh)
	var userID string
	var deviceID *string
	if s.devices != nil {
		var err error
		if userID, deviceID, err = s.tokens.OwnerOfHash(ctx, hash); err != nil && !errors.Is(err, model.ErrNotFound) {
			slog.Warn("logout: device lookup failed", "err", err.Error())
		}
	}
	if err := s.tokens.RevokeFamilyOfHash(ctx, hash, s.now()); err != nil {
		return err
	}
	if deviceID != nil && *deviceID != "" {
		if err := s.devices.ClearToken(ctx, userID, *deviceID); err != nil {
			slog.Warn("logout: clearing the device token failed", "err", err.Error())
		}
	}
	return nil
}

// WithDevices makes logout stop pushes to the logged-out device (B7a spec 5.3).
func (s *AuthService) WithDevices(d DeviceStore) *AuthService {
	s.devices = d
	return s
}

// EnsureUser finds or creates the user behind (provider, subject) without
// issuing any token. Used by the seed tool.
func (s *AuthService) EnsureUser(ctx context.Context, provider, subject string) (string, error) {
	return s.findOrCreateUser(ctx, provider, subject)
}
