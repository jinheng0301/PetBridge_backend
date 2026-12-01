package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/jinheng0301/petbridge/internal/model"
	"github.com/jinheng0301/petbridge/internal/service"
)

// Deps are what find-email and delete need beyond the database (B8a spec 5.2).
type Deps struct {
	Hash    func(email string) string // emailhash.New(JWT_SIGNING_KEY)
	Deleter interface {
		Request(ctx context.Context, userID string) (model.AccountState, error)
	}
}

var uuidRE = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// findEmail lists the accounts whose sign-in has the hash of the given email.
// It only reads.
func findEmail(ctx context.Context, pool *pgxpool.Pool, args []string, out io.Writer, deps Deps) error {
	if len(args) != 1 || deps.Hash == nil {
		return usageErr("find-email needs one email address")
	}
	h := deps.Hash(args[0])
	if h == "" {
		return usageErr("find-email needs one email address")
	}
	rows, err := pool.Query(ctx, `
		select a.user_id::text, a.provider, coalesce(u.nickname, '-'), u.status, u.created_at,
			(select count(*) from room_members m where m.user_id = u.id and m.left_at is null)
		from auth_identities a join users u on u.id = a.user_id
		where a.email_hash = $1 and u.status <> 'deleted' order by a.created_at, a.id`, h)
	if err != nil {
		return err
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var id, provider, nick, status string
		var created time.Time
		var seats int
		if err := rows.Scan(&id, &provider, &nick, &status, &created, &seats); err != nil {
			return err
		}
		if n == 0 {
			fmt.Fprintln(out, "user_id\tprovider\tnickname\tstatus\tcreated_at\trooms")
		}
		n++
		fmt.Fprintf(out, "%s\t%s\t%s\t%s\t%s\t%d\n", id, provider, oneLine(nick), status, created.UTC().Format(time.RFC3339), seats)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	if n == 0 {
		_, err = fmt.Fprintln(out, "no account")
	}
	return err
}

// deleteUser starts the deletion of one account exactly as DELETE /me does.
func deleteUser(ctx context.Context, args []string, out io.Writer, deps Deps) error {
	if len(args) != 1 || !uuidRE.MatchString(args[0]) {
		return usageErr("delete needs one user_id (find it with find-email)")
	}
	if deps.Deleter == nil {
		return errors.New("delete is not available: no deletion service")
	}
	st, err := deps.Deleter.Request(ctx, args[0])
	switch {
	case errors.Is(err, service.ErrAccountDisabled):
		return fmt.Errorf("%s is banned or already deleted; banned accounts cannot be deleted: %w", args[0], err)
	case err != nil:
		return err
	}
	until := "-"
	if st.DeleteAfter != nil {
		until = st.DeleteAfter.UTC().Format(time.RFC3339)
	}
	_, err = fmt.Fprintf(out, "%s\t%s\tdelete_after %s\n", args[0], st.Status, until)
	return err
}
