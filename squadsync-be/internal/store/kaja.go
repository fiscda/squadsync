package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"squadsync-be/internal/domain"
)

const etkezesColumns = `id, esemeny_id, name, position, created_at`

func scanEtkezes(row rowScanner) (domain.Etkezes, error) {
	var e domain.Etkezes
	var createdAt string
	if err := row.Scan(&e.ID, &e.EsemenyID, &e.Name, &e.Position, &createdAt); err != nil {
		return domain.Etkezes{}, err
	}
	var err error
	if e.CreatedAt, err = parseTime(createdAt); err != nil {
		return domain.Etkezes{}, err
	}
	return e, nil
}

// InsertEtkezes stores a new Etkezes.
func (q Queries) InsertEtkezes(ctx context.Context, e domain.Etkezes) error {
	_, err := q.db.ExecContext(ctx,
		`INSERT INTO etkezes (`+etkezesColumns+`) VALUES (?, ?, ?, ?, ?)`,
		e.ID, e.EsemenyID, e.Name, e.Position, formatTime(e.CreatedAt),
	)
	if err != nil {
		return fmt.Errorf("insert etkezes: %w", err)
	}
	return nil
}

// FindEtkezes returns the Etkezes with the given id, or ErrNotFound.
func (q Queries) FindEtkezes(ctx context.Context, id string) (domain.Etkezes, error) {
	e, err := scanEtkezes(q.db.QueryRowContext(ctx, `SELECT `+etkezesColumns+` FROM etkezes WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Etkezes{}, ErrNotFound
	}
	if err != nil {
		return domain.Etkezes{}, fmt.Errorf("find etkezes: %w", err)
	}
	return e, nil
}

// ListEtkezesek returns the Esemeny's Etkezesek in the Szervezo's order.
func (q Queries) ListEtkezesek(ctx context.Context, esemenyID string) ([]domain.Etkezes, error) {
	rows, err := q.db.QueryContext(ctx,
		`SELECT `+etkezesColumns+` FROM etkezes WHERE esemeny_id = ? ORDER BY position, created_at, rowid`, esemenyID)
	if err != nil {
		return nil, fmt.Errorf("list etkezesek: %w", err)
	}
	defer rows.Close()
	var list []domain.Etkezes
	for rows.Next() {
		e, err := scanEtkezes(rows)
		if err != nil {
			return nil, fmt.Errorf("list etkezesek: %w", err)
		}
		list = append(list, e)
	}
	return list, rows.Err()
}

// RenameEtkezes changes an Etkezes's name.
func (q Queries) RenameEtkezes(ctx context.Context, id, name string) error {
	res, err := q.db.ExecContext(ctx, `UPDATE etkezes SET name = ? WHERE id = ?`, name, id)
	if err != nil {
		return fmt.Errorf("rename etkezes: %w", err)
	}
	return expectOneRow(res, "rename etkezes")
}

// SetEtkezesPosition moves an Etkezes to a place in the order.
func (q Queries) SetEtkezesPosition(ctx context.Context, id string, position int) error {
	res, err := q.db.ExecContext(ctx, `UPDATE etkezes SET position = ? WHERE id = ?`, position, id)
	if err != nil {
		return fmt.Errorf("set etkezes position: %w", err)
	}
	return expectOneRow(res, "set etkezes position")
}

// DeleteEtkezes deletes an Etkezes with its Javaslatok and their
// Szavazatok.
func (q Queries) DeleteEtkezes(ctx context.Context, id string) error {
	res, err := q.db.ExecContext(ctx, `DELETE FROM etkezes WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete etkezes: %w", err)
	}
	return expectOneRow(res, "delete etkezes")
}

// InsertJavaslat stores a new Javaslat.
func (q Queries) InsertJavaslat(ctx context.Context, j domain.Javaslat) error {
	_, err := q.db.ExecContext(ctx,
		`INSERT INTO javaslat (id, etkezes_id, name, note, added_by, nyertes, created_at) VALUES (?, ?, ?, ?, ?, 0, ?)`,
		j.ID, j.EtkezesID, j.Name, j.Note, j.AddedBy, formatTime(j.CreatedAt),
	)
	if err != nil {
		return fmt.Errorf("insert javaslat: %w", err)
	}
	return nil
}

// javaslatSelect reads a Javaslat with its Esemeny and its adder's name.
const javaslatSelect = `SELECT j.id, j.etkezes_id, e.esemeny_id, j.name, j.note, j.added_by, f.name, j.nyertes, j.created_at
	FROM javaslat j
	JOIN etkezes e ON e.id = j.etkezes_id
	JOIN felhasznalo f ON f.id = j.added_by`

func scanJavaslat(row rowScanner) (domain.Javaslat, error) {
	var j domain.Javaslat
	var nyertes int
	var createdAt string
	if err := row.Scan(&j.ID, &j.EtkezesID, &j.EsemenyID, &j.Name, &j.Note, &j.AddedBy, &j.AddedByName, &nyertes, &createdAt); err != nil {
		return domain.Javaslat{}, err
	}
	j.Nyertes = nyertes == 1
	var err error
	if j.CreatedAt, err = parseTime(createdAt); err != nil {
		return domain.Javaslat{}, err
	}
	return j, nil
}

// FindJavaslat returns the Javaslat with the given id, or ErrNotFound.
func (q Queries) FindJavaslat(ctx context.Context, id string) (domain.Javaslat, error) {
	j, err := scanJavaslat(q.db.QueryRowContext(ctx, javaslatSelect+` WHERE j.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Javaslat{}, ErrNotFound
	}
	if err != nil {
		return domain.Javaslat{}, fmt.Errorf("find javaslat: %w", err)
	}
	return j, nil
}

// ListJavaslatokOfEsemeny returns every Javaslat of the Esemeny's Etkezesek,
// oldest first.
func (q Queries) ListJavaslatokOfEsemeny(ctx context.Context, esemenyID string) ([]domain.Javaslat, error) {
	rows, err := q.db.QueryContext(ctx, javaslatSelect+` WHERE e.esemeny_id = ? ORDER BY j.created_at, j.rowid`, esemenyID)
	if err != nil {
		return nil, fmt.Errorf("list javaslatok: %w", err)
	}
	defer rows.Close()
	var list []domain.Javaslat
	for rows.Next() {
		j, err := scanJavaslat(rows)
		if err != nil {
			return nil, fmt.Errorf("list javaslatok: %w", err)
		}
		list = append(list, j)
	}
	return list, rows.Err()
}

// DeleteJavaslat deletes a Javaslat with its Szavazatok.
func (q Queries) DeleteJavaslat(ctx context.Context, id string) error {
	res, err := q.db.ExecContext(ctx, `DELETE FROM javaslat WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete javaslat: %w", err)
	}
	return expectOneRow(res, "delete javaslat")
}

// SetNyertes makes the Javaslat the winner of its Etkezes, replacing the
// earlier winner; "" clears the winner.
func (q Queries) SetNyertes(ctx context.Context, etkezesID, javaslatID string) error {
	if _, err := q.db.ExecContext(ctx, `UPDATE javaslat SET nyertes = 0 WHERE etkezes_id = ?`, etkezesID); err != nil {
		return fmt.Errorf("clear nyertes: %w", err)
	}
	if javaslatID == "" {
		return nil
	}
	res, err := q.db.ExecContext(ctx, `UPDATE javaslat SET nyertes = 1 WHERE id = ? AND etkezes_id = ?`, javaslatID, etkezesID)
	if err != nil {
		return fmt.Errorf("set nyertes: %w", err)
	}
	return expectOneRow(res, "set nyertes")
}

// ListSzavazatokOfEsemeny returns every Szavazat on the Esemeny's
// Javaslatok, ordered by the holder's name.
func (q Queries) ListSzavazatokOfEsemeny(ctx context.Context, esemenyID string) ([]domain.Szavazat, error) {
	rows, err := q.db.QueryContext(ctx,
		`SELECT s.javaslat_id, COALESCE(s.felhasznalo_id, ''), COALESCE(s.vendeg_id, ''), COALESCE(f.name, vg.name, '')
		 FROM javaslat_szavazat s
		 JOIN javaslat j ON j.id = s.javaslat_id
		 JOIN etkezes e ON e.id = j.etkezes_id
		 LEFT JOIN felhasznalo f ON f.id = s.felhasznalo_id
		 LEFT JOIN vendeg vg ON vg.id = s.vendeg_id
		 WHERE e.esemeny_id = ?
		 ORDER BY COALESCE(f.name, vg.name, ''), s.felhasznalo_id, s.vendeg_id`,
		esemenyID,
	)
	if err != nil {
		return nil, fmt.Errorf("list szavazatok: %w", err)
	}
	defer rows.Close()
	var list []domain.Szavazat
	for rows.Next() {
		var s domain.Szavazat
		if err := rows.Scan(&s.JavaslatID, &s.Holder.FelhasznaloID, &s.Holder.VendegID, &s.Name); err != nil {
			return nil, fmt.Errorf("list szavazatok: %w", err)
		}
		list = append(list, s)
	}
	return list, rows.Err()
}

// SetSzavazat makes the holder back the Javaslat (a no-op if they already
// do) or, with backed false, stop backing it.
func (q Queries) SetSzavazat(ctx context.Context, javaslatID string, h domain.ClaimHolder, backed bool, at time.Time) error {
	f, v := holderColumns(h)
	if !backed {
		_, err := q.db.ExecContext(ctx,
			`DELETE FROM javaslat_szavazat WHERE javaslat_id = ? AND felhasznalo_id IS ? AND vendeg_id IS ?`, javaslatID, f, v)
		if err != nil {
			return fmt.Errorf("delete szavazat: %w", err)
		}
		return nil
	}
	conflict := `(javaslat_id, felhasznalo_id) WHERE felhasznalo_id IS NOT NULL`
	if h.VendegID != "" {
		conflict = `(javaslat_id, vendeg_id) WHERE vendeg_id IS NOT NULL`
	}
	_, err := q.db.ExecContext(ctx,
		`INSERT INTO javaslat_szavazat (javaslat_id, felhasznalo_id, vendeg_id, created_at)
		 VALUES (?, ?, ?, ?) ON CONFLICT `+conflict+` DO NOTHING`,
		javaslatID, f, v, formatTime(at),
	)
	if err != nil {
		return fmt.Errorf("set szavazat: %w", err)
	}
	return nil
}
