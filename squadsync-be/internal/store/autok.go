package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"squadsync-be/internal/domain"
)

const autoColumns = `a.id, a.esemeny_id, a.sofor_id, f.name, a.seats, a.note, a.created_at`

const autoFrom = ` FROM auto a JOIN felhasznalo f ON f.id = a.sofor_id`

func scanAuto(row rowScanner) (domain.Auto, error) {
	var a domain.Auto
	var createdAt string
	if err := row.Scan(&a.ID, &a.EsemenyID, &a.SoforID, &a.SoforName, &a.Seats, &a.Note, &createdAt); err != nil {
		return domain.Auto{}, err
	}
	var err error
	if a.CreatedAt, err = parseTime(createdAt); err != nil {
		return domain.Auto{}, err
	}
	return a, nil
}

// InsertAuto stores a new Auto.
func (q Queries) InsertAuto(ctx context.Context, a domain.Auto) error {
	_, err := q.db.ExecContext(ctx,
		`INSERT INTO auto (id, esemeny_id, sofor_id, seats, note, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
		a.ID, a.EsemenyID, a.SoforID, a.Seats, a.Note, formatTime(a.CreatedAt),
	)
	if err != nil {
		return fmt.Errorf("insert auto: %w", err)
	}
	return nil
}

// FindAuto returns the Auto with the given id, or ErrNotFound.
func (q Queries) FindAuto(ctx context.Context, id string) (domain.Auto, error) {
	a, err := scanAuto(q.db.QueryRowContext(ctx, `SELECT `+autoColumns+autoFrom+` WHERE a.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Auto{}, ErrNotFound
	}
	if err != nil {
		return domain.Auto{}, fmt.Errorf("find auto: %w", err)
	}
	return a, nil
}

// FindAutoOfSofor returns the Auto the Felhasznalo drives in the Esemeny,
// or ErrNotFound.
func (q Queries) FindAutoOfSofor(ctx context.Context, esemenyID, soforID string) (domain.Auto, error) {
	a, err := scanAuto(q.db.QueryRowContext(ctx,
		`SELECT `+autoColumns+autoFrom+` WHERE a.esemeny_id = ? AND a.sofor_id = ?`, esemenyID, soforID))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Auto{}, ErrNotFound
	}
	if err != nil {
		return domain.Auto{}, fmt.Errorf("find auto of sofor: %w", err)
	}
	return a, nil
}

// ListAutok returns the Esemeny's Autok, oldest first.
func (q Queries) ListAutok(ctx context.Context, esemenyID string) ([]domain.Auto, error) {
	rows, err := q.db.QueryContext(ctx,
		`SELECT `+autoColumns+autoFrom+` WHERE a.esemeny_id = ? ORDER BY a.created_at, a.rowid`, esemenyID)
	if err != nil {
		return nil, fmt.Errorf("list autok: %w", err)
	}
	defer rows.Close()
	var list []domain.Auto
	for rows.Next() {
		a, err := scanAuto(rows)
		if err != nil {
			return nil, fmt.Errorf("list autok: %w", err)
		}
		list = append(list, a)
	}
	return list, rows.Err()
}

// UpdateAuto changes an Auto's seats and note.
func (q Queries) UpdateAuto(ctx context.Context, id string, seats int, note string) error {
	res, err := q.db.ExecContext(ctx, `UPDATE auto SET seats = ?, note = ? WHERE id = ?`, seats, note, id)
	if err != nil {
		return fmt.Errorf("update auto: %w", err)
	}
	return expectOneRow(res, "update auto")
}

// DeleteAuto deletes an Auto with its passengers' seats.
func (q Queries) DeleteAuto(ctx context.Context, id string) error {
	res, err := q.db.ExecContext(ctx, `DELETE FROM auto WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete auto: %w", err)
	}
	return expectOneRow(res, "delete auto")
}

// ListUtasokOfEsemeny returns every seat taken in the Esemeny's Autok,
// ordered by the passenger's name (a name-only
// Vendeg's by their name too).
func (q Queries) ListUtasokOfEsemeny(ctx context.Context, esemenyID string) ([]domain.Utas, error) {
	rows, err := q.db.QueryContext(ctx,
		`SELECT u.auto_id, COALESCE(u.felhasznalo_id, ''), COALESCE(u.vendeg_id, ''), COALESCE(f.name, vg.name, '')
		 FROM auto_utas u
		 LEFT JOIN felhasznalo f ON f.id = u.felhasznalo_id
		 LEFT JOIN vendeg vg ON vg.id = u.vendeg_id
		 WHERE u.esemeny_id = ?
		 ORDER BY COALESCE(f.name, vg.name, ''), u.felhasznalo_id, u.vendeg_id`,
		esemenyID,
	)
	if err != nil {
		return nil, fmt.Errorf("list utasok: %w", err)
	}
	defer rows.Close()
	var list []domain.Utas
	for rows.Next() {
		var u domain.Utas
		if err := rows.Scan(&u.AutoID, &u.Holder.FelhasznaloID, &u.Holder.VendegID, &u.Name); err != nil {
			return nil, fmt.Errorf("list utasok: %w", err)
		}
		list = append(list, u)
	}
	return list, rows.Err()
}

// SetUles gives the holder a seat in the Auto, replacing any seat they hold
// in the Esemeny.
func (q Queries) SetUles(ctx context.Context, esemenyID, autoID string, h domain.ClaimHolder, at time.Time) error {
	f, v := holderColumns(h)
	conflict := `(esemeny_id, felhasznalo_id) WHERE felhasznalo_id IS NOT NULL`
	if h.VendegID != "" {
		conflict = `(esemeny_id, vendeg_id) WHERE vendeg_id IS NOT NULL`
	}
	_, err := q.db.ExecContext(ctx,
		`INSERT INTO auto_utas (auto_id, esemeny_id, felhasznalo_id, vendeg_id, created_at)
		 VALUES (?, ?, ?, ?, ?)
		 ON CONFLICT `+conflict+` DO UPDATE SET auto_id = excluded.auto_id, created_at = excluded.created_at`,
		autoID, esemenyID, f, v, formatTime(at),
	)
	if err != nil {
		return fmt.Errorf("set ules: %w", err)
	}
	return nil
}

// DeleteUles removes the holder's seat in the Esemeny, if they have one.
func (q Queries) DeleteUles(ctx context.Context, esemenyID string, h domain.ClaimHolder) error {
	f, v := holderColumns(h)
	_, err := q.db.ExecContext(ctx,
		`DELETE FROM auto_utas WHERE esemeny_id = ? AND felhasznalo_id IS ? AND vendeg_id IS ?`, esemenyID, f, v)
	if err != nil {
		return fmt.Errorf("delete ules: %w", err)
	}
	return nil
}

// ListSajatUton returns everyone marked saját úton in the Esemeny, ordered
// by name.
func (q Queries) ListSajatUton(ctx context.Context, esemenyID string) ([]domain.SajatUton, error) {
	rows, err := q.db.QueryContext(ctx,
		`SELECT COALESCE(s.felhasznalo_id, ''), COALESCE(s.vendeg_id, ''), COALESCE(f.name, vg.name, '')
		 FROM sajat_uton s
		 LEFT JOIN felhasznalo f ON f.id = s.felhasznalo_id
		 LEFT JOIN vendeg vg ON vg.id = s.vendeg_id
		 WHERE s.esemeny_id = ?
		 ORDER BY COALESCE(f.name, vg.name, ''), s.felhasznalo_id, s.vendeg_id`,
		esemenyID,
	)
	if err != nil {
		return nil, fmt.Errorf("list sajat uton: %w", err)
	}
	defer rows.Close()
	var list []domain.SajatUton
	for rows.Next() {
		var s domain.SajatUton
		if err := rows.Scan(&s.Holder.FelhasznaloID, &s.Holder.VendegID, &s.Name); err != nil {
			return nil, fmt.Errorf("list sajat uton: %w", err)
		}
		list = append(list, s)
	}
	return list, rows.Err()
}

// SetSajatUton marks the holder saját úton, or removes the mark.
func (q Queries) SetSajatUton(ctx context.Context, esemenyID string, h domain.ClaimHolder, on bool, at time.Time) error {
	f, v := holderColumns(h)
	if !on {
		_, err := q.db.ExecContext(ctx,
			`DELETE FROM sajat_uton WHERE esemeny_id = ? AND felhasznalo_id IS ? AND vendeg_id IS ?`, esemenyID, f, v)
		if err != nil {
			return fmt.Errorf("delete sajat uton: %w", err)
		}
		return nil
	}
	conflict := `(esemeny_id, felhasznalo_id) WHERE felhasznalo_id IS NOT NULL`
	if h.VendegID != "" {
		conflict = `(esemeny_id, vendeg_id) WHERE vendeg_id IS NOT NULL`
	}
	_, err := q.db.ExecContext(ctx,
		`INSERT INTO sajat_uton (esemeny_id, felhasznalo_id, vendeg_id, created_at)
		 VALUES (?, ?, ?, ?) ON CONFLICT `+conflict+` DO NOTHING`,
		esemenyID, f, v, formatTime(at),
	)
	if err != nil {
		return fmt.Errorf("set sajat uton: %w", err)
	}
	return nil
}

// FindAutoigeny returns how many Autok the Esemeny needs, 0 when no need
// is set.
func (q Queries) FindAutoigeny(ctx context.Context, esemenyID string) (int, error) {
	var darab int
	err := q.db.QueryRowContext(ctx, `SELECT darab FROM autoigeny WHERE esemeny_id = ?`, esemenyID).Scan(&darab)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("find autoigeny: %w", err)
	}
	return darab, nil
}

// SetAutoigeny stores how many Autok the Esemeny needs (0 for none).
func (q Queries) SetAutoigeny(ctx context.Context, esemenyID string, darab int, at time.Time) error {
	_, err := q.db.ExecContext(ctx,
		`INSERT INTO autoigeny (esemeny_id, darab, updated_at) VALUES (?, ?, ?)
		 ON CONFLICT (esemeny_id) DO UPDATE SET darab = excluded.darab, updated_at = excluded.updated_at`,
		esemenyID, darab, formatTime(at),
	)
	if err != nil {
		return fmt.Errorf("set autoigeny: %w", err)
	}
	return nil
}

// ListAutovalaszok returns the Esemeny's Autovalaszok, ordered by name.
func (q Queries) ListAutovalaszok(ctx context.Context, esemenyID string) ([]domain.Autovalasz, error) {
	rows, err := q.db.QueryContext(ctx,
		`SELECT v.felhasznalo_id, f.name, v.hoz FROM autovalasz v JOIN felhasznalo f ON f.id = v.felhasznalo_id
		 WHERE v.esemeny_id = ? ORDER BY f.name, v.felhasznalo_id`, esemenyID)
	if err != nil {
		return nil, fmt.Errorf("list autovalaszok: %w", err)
	}
	defer rows.Close()
	out := []domain.Autovalasz{}
	for rows.Next() {
		var v domain.Autovalasz
		if err := rows.Scan(&v.FelhasznaloID, &v.Name, &v.Hoz); err != nil {
			return nil, fmt.Errorf("list autovalaszok: %w", err)
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list autovalaszok: %w", err)
	}
	return out, nil
}

// SetAutovalasz stores the Felhasznalo's Autovalasz for the Esemeny.
func (q Queries) SetAutovalasz(ctx context.Context, esemenyID, felhasznaloID string, hoz bool, at time.Time) error {
	_, err := q.db.ExecContext(ctx,
		`INSERT INTO autovalasz (esemeny_id, felhasznalo_id, hoz, updated_at) VALUES (?, ?, ?, ?)
		 ON CONFLICT (esemeny_id, felhasznalo_id) DO UPDATE SET hoz = excluded.hoz, updated_at = excluded.updated_at`,
		esemenyID, felhasznaloID, hoz, formatTime(at),
	)
	if err != nil {
		return fmt.Errorf("set autovalasz: %w", err)
	}
	return nil
}

// DeleteAutovalasz removes the Felhasznalo's Autovalasz, if any.
func (q Queries) DeleteAutovalasz(ctx context.Context, esemenyID, felhasznaloID string) error {
	if _, err := q.db.ExecContext(ctx,
		`DELETE FROM autovalasz WHERE esemeny_id = ? AND felhasznalo_id = ?`, esemenyID, felhasznaloID); err != nil {
		return fmt.Errorf("delete autovalasz: %w", err)
	}
	return nil
}
