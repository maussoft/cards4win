package main

import (
	"database/sql"
	"fmt"
	"time"

	_ "modernc.org/sqlite"
)

// The database holds a row for every game that was tried: how the search
// ended and, for a game that is won, the moves of the player that win it,
// packed by search.Encode. The moves that the game makes itself are not
// stored: they follow from the moves of the player.
const schema = `
CREATE TABLE IF NOT EXISTS games (
	variant    TEXT    NOT NULL,           -- like "klondike-3"
	number     INTEGER NOT NULL,           -- the game number, 1 to 1000000
	status     TEXT    NOT NULL CHECK (status IN ('won', 'exhausted', 'gave_up')),
	moves      INTEGER,                    -- the moves of the player that win it
	solution   BLOB,                       -- those moves, packed
	nodes      INTEGER NOT NULL,           -- the games that the search looked at
	node_limit INTEGER NOT NULL,           -- how many it could look at, 0 is no limit
	millis     INTEGER NOT NULL,           -- how long the search took
	solved_at  TEXT    NOT NULL,           -- when, in UTC
	PRIMARY KEY (variant, number)
) WITHOUT ROWID;

CREATE VIEW IF NOT EXISTS winnable AS
	SELECT variant, number, moves, solution FROM games WHERE status = 'won';
`

type db struct{ *sql.DB }

func openDB(path string) (*db, error) {
	d, err := sql.Open("sqlite", "file:"+path+"?_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	d.SetMaxOpenConns(1) // one writer, and no locks to wait for
	if _, err := d.Exec(schema); err != nil {
		d.Close()
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &db{d}, nil
}

// row is a game in the database.
type row struct {
	Variant   string
	Number    int
	Status    string
	Moves     int
	Solution  []byte
	Nodes     int
	NodeLimit int
	Millis    int64
}

// tried returns the games of a variant that are in the database, by number.
func (d *db) tried(variant string) (map[int]row, error) {
	rows, err := d.Query(`SELECT number, status, node_limit FROM games WHERE variant = ?`, variant)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	m := map[int]row{}
	for rows.Next() {
		r := row{Variant: variant}
		if err := rows.Scan(&r.Number, &r.Status, &r.NodeLimit); err != nil {
			return nil, err
		}
		m[r.Number] = r
	}
	return m, rows.Err()
}

// save writes rows in one transaction, over what was there.
func (d *db) save(rows []row) error {
	tx, err := d.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	st, err := tx.Prepare(`INSERT OR REPLACE INTO games
		(variant, number, status, moves, solution, nodes, node_limit, millis, solved_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer st.Close()
	now := time.Now().UTC().Format(time.RFC3339)
	for _, r := range rows {
		var moves any
		if r.Status == "won" {
			moves = r.Moves
		}
		if _, err := st.Exec(r.Variant, r.Number, r.Status, moves, r.Solution, r.Nodes, r.NodeLimit, r.Millis, now); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// games returns the rows of variants, in the order of the variants and
// then by number, with the numbers from..to.
func (d *db) games(variants []string, from, to int, wonOnly bool) ([]row, error) {
	var out []row
	for _, v := range variants {
		q := `SELECT number, status, COALESCE(moves, 0), solution, nodes, node_limit, millis
			FROM games WHERE variant = ? AND number BETWEEN ? AND ?`
		if wonOnly {
			q += ` AND status = 'won'`
		}
		rows, err := d.Query(q+` ORDER BY number`, v, from, to)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			r := row{Variant: v}
			if err := rows.Scan(&r.Number, &r.Status, &r.Moves, &r.Solution, &r.Nodes, &r.NodeLimit, &r.Millis); err != nil {
				rows.Close()
				return nil, err
			}
			out = append(out, r)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
	}
	return out, nil
}
