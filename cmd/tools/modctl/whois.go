package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"regexp"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var logHashRE = regexp.MustCompile(`^[0-9a-f]{16}$`)

// whoisBatch is a var only so tests can cover several batches.
var whoisBatch = 1000

// whois finds the user whose id hashes to the user_id seen in the logs. The
// hash cannot be reversed, so every user is tried.
func whois(ctx context.Context, pool *pgxpool.Pool, args []string, out io.Writer, hashID func(string) string) error {
	if len(args) != 1 || !logHashRE.MatchString(args[0]) {
		return usageErr("whois needs the 16 hex digits of a logged user_id")
	}
	type user struct{ ID, Status string }
	after := "00000000-0000-0000-0000-000000000000"
	for {
		rows, err := pool.Query(ctx, `select id::text, status from users where id > $1::uuid order by id limit $2`, after, whoisBatch)
		if err != nil {
			return err
		}
		users, err := pgx.CollectRows(rows, pgx.RowToStructByPos[user])
		if err != nil {
			return err
		}
		for _, u := range users {
			if hashID(u.ID) == args[0] {
				_, err := fmt.Fprintf(out, "%s\t%s\n", u.ID, u.Status)
				return err
			}
		}
		if len(users) < whoisBatch {
			return errors.New("no user matches")
		}
		after = users[len(users)-1].ID
	}
}
