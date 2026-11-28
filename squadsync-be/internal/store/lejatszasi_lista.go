package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"squadsync-be/internal/domain"
)

// ErrDalDuplicate means the track is already on the Esemeny's Lejatszasi
// lista (the dal_esemeny_track index).
var ErrDalDuplicate = errors.New("store: the track is already on the lejatszasi lista")

// FindLejatszasiListaPlaylist returns the Esemeny's Spotify playlist, or
// ErrNotFound while it has none.
func (q Queries) FindLejatszasiListaPlaylist(ctx context.Context, esemenyID string) (domain.LejatszasiListaPlaylist, error) {
	var p domain.LejatszasiListaPlaylist
	var createdAt string
	err := q.db.QueryRowContext(ctx,
		`SELECT esemeny_id, playlist_id, playlist_url, created_at FROM lejatszasi_lista WHERE esemeny_id = ?`, esemenyID,
	).Scan(&p.EsemenyID, &p.PlaylistID, &p.URL, &createdAt)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.LejatszasiListaPlaylist{}, ErrNotFound
	}
	if err != nil {
		return domain.LejatszasiListaPlaylist{}, fmt.Errorf("find lejatszasi lista: %w", err)
	}
	if p.CreatedAt, err = parseTime(createdAt); err != nil {
		return domain.LejatszasiListaPlaylist{}, err
	}
	return p, nil
}

// InsertLejatszasiListaPlaylist stores the Esemeny's Spotify playlist. It
// reports false, and changes nothing, when the Esemeny already has one.
func (q Queries) InsertLejatszasiListaPlaylist(ctx context.Context, p domain.LejatszasiListaPlaylist) (bool, error) {
	res, err := q.db.ExecContext(ctx,
		`INSERT INTO lejatszasi_lista (esemeny_id, playlist_id, playlist_url, created_at) VALUES (?, ?, ?, ?)
		 ON CONFLICT (esemeny_id) DO NOTHING`,
		p.EsemenyID, p.PlaylistID, p.URL, formatTime(p.CreatedAt))
	if err != nil {
		return false, fmt.Errorf("insert lejatszasi lista: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("insert lejatszasi lista: %w", err)
	}
	return n == 1, nil
}

// HasPendingJob tells whether the Esemeny has a pending job of the kind.
func (q Queries) HasPendingJob(ctx context.Context, kind, esemenyID string) (bool, error) {
	var found bool
	err := q.db.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM job WHERE kind = ? AND esemeny_id = ? AND done_at IS NULL)`,
		kind, esemenyID).Scan(&found)
	if err != nil {
		return false, fmt.Errorf("find pending job: %w", err)
	}
	return found, nil
}

const dalColumns = `d.id, d.esemeny_id, d.track_id, d.cim, d.eloadok, d.added_by, COALESCE(f.name, ''), d.felkerult_at, d.created_at`

const dalFrom = ` FROM dal d LEFT JOIN felhasznalo f ON f.id = d.added_by`

func scanDal(row rowScanner) (domain.Dal, error) {
	var d domain.Dal
	var felkerult sql.NullString
	var createdAt string
	if err := row.Scan(&d.ID, &d.EsemenyID, &d.TrackID, &d.Cim, &d.Eloadok, &d.AddedBy, &d.AddedByName, &felkerult, &createdAt); err != nil {
		return domain.Dal{}, err
	}
	var err error
	if d.FelkerultAt, err = parseNullTime(felkerult); err != nil {
		return domain.Dal{}, err
	}
	if d.CreatedAt, err = parseTime(createdAt); err != nil {
		return domain.Dal{}, err
	}
	return d, nil
}

// InsertDal stores a new Dal. A track already on the Esemeny's list gives
// ErrDalDuplicate.
func (q Queries) InsertDal(ctx context.Context, d domain.Dal) error {
	_, err := q.db.ExecContext(ctx,
		`INSERT INTO dal (id, esemeny_id, track_id, cim, eloadok, added_by, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		d.ID, d.EsemenyID, d.TrackID, d.Cim, d.Eloadok, d.AddedBy, formatTime(d.CreatedAt))
	if err != nil && strings.Contains(err.Error(), "UNIQUE constraint failed") {
		return ErrDalDuplicate
	}
	if err != nil {
		return fmt.Errorf("insert dal: %w", err)
	}
	return nil
}

// FindDal returns the Dal with the given id, or ErrNotFound.
func (q Queries) FindDal(ctx context.Context, id string) (domain.Dal, error) {
	d, err := scanDal(q.db.QueryRowContext(ctx, `SELECT `+dalColumns+dalFrom+` WHERE d.id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Dal{}, ErrNotFound
	}
	if err != nil {
		return domain.Dal{}, fmt.Errorf("find dal: %w", err)
	}
	return d, nil
}

// FindDalByTrack returns the Esemeny's Dal of the track, or ErrNotFound.
func (q Queries) FindDalByTrack(ctx context.Context, esemenyID, trackID string) (domain.Dal, error) {
	d, err := scanDal(q.db.QueryRowContext(ctx,
		`SELECT `+dalColumns+dalFrom+` WHERE d.esemeny_id = ? AND d.track_id = ?`, esemenyID, trackID))
	if errors.Is(err, sql.ErrNoRows) {
		return domain.Dal{}, ErrNotFound
	}
	if err != nil {
		return domain.Dal{}, fmt.Errorf("find dal: %w", err)
	}
	return d, nil
}

// ListDalok returns the Esemeny's Dalok, oldest first.
func (q Queries) ListDalok(ctx context.Context, esemenyID string) ([]domain.Dal, error) {
	rows, err := q.db.QueryContext(ctx,
		`SELECT `+dalColumns+dalFrom+` WHERE d.esemeny_id = ? ORDER BY d.created_at, d.rowid`, esemenyID)
	if err != nil {
		return nil, fmt.Errorf("list dalok: %w", err)
	}
	defer rows.Close()
	list := []domain.Dal{}
	for rows.Next() {
		d, err := scanDal(rows)
		if err != nil {
			return nil, fmt.Errorf("list dalok: %w", err)
		}
		list = append(list, d)
	}
	return list, rows.Err()
}

// DeleteDal deletes a Dal, or returns ErrNotFound.
func (q Queries) DeleteDal(ctx context.Context, id string) error {
	res, err := q.db.ExecContext(ctx, `DELETE FROM dal WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete dal: %w", err)
	}
	return expectOneRow(res, "delete dal")
}

// SetDalTrack stores the Dal's name and artists from Spotify.
func (q Queries) SetDalTrack(ctx context.Context, id, cim, eloadok string) error {
	_, err := q.db.ExecContext(ctx, `UPDATE dal SET cim = ?, eloadok = ? WHERE id = ?`, cim, eloadok, id)
	if err != nil {
		return fmt.Errorf("set dal track: %w", err)
	}
	return nil
}

// SetDalFelkerult records that the Dal was added to the Spotify playlist.
func (q Queries) SetDalFelkerult(ctx context.Context, id string, at time.Time) error {
	_, err := q.db.ExecContext(ctx, `UPDATE dal SET felkerult_at = ? WHERE id = ?`, formatTime(at), id)
	if err != nil {
		return fmt.Errorf("set dal felkerult: %w", err)
	}
	return nil
}

// LejatszasiListaEsemeny is an Esemeny someone may add a Dal to, with its
// Csoport's name.
type LejatszasiListaEsemeny struct {
	Esemeny     domain.Esemeny
	CsoportName string
}

// ListLejatszasiListaEsemenyek returns the Veglegesitve and Lezajlott
// Esemenyek with Lejatszasi lista on where the Felhasznalo answered igen to
// the confirmed Idopont (those they may be a Resztvevo of), newest first.
func (q Queries) ListLejatszasiListaEsemenyek(ctx context.Context, felhasznaloID string) ([]LejatszasiListaEsemeny, error) {
	rows, err := q.db.QueryContext(ctx,
		`SELECT `+esemenyColumns+`, (SELECT c.name FROM csoport c WHERE c.id = esemeny.csoport_id)
		 FROM esemeny
		 WHERE allapot IN ('veglegesitve', 'lezajlott')
		   AND EXISTS (SELECT 1 FROM kiegeszito k WHERE k.esemeny_id = esemeny.id AND k.kind = 'lejatszasi_lista' AND k.enabled = 1)
		   AND EXISTS (SELECT 1 FROM visszajelzes v WHERE v.idopont_id = esemeny.confirmed_idopont_id
		                 AND v.felhasznalo_id = ? AND v.valasz = 'igen')
		 ORDER BY created_at DESC, id`,
		felhasznaloID)
	if err != nil {
		return nil, fmt.Errorf("list lejatszasi lista esemenyek: %w", err)
	}
	defer rows.Close()
	var list []LejatszasiListaEsemeny
	for rows.Next() {
		var item LejatszasiListaEsemeny
		var name sql.NullString
		e, err := scanEsemeny(rows, &name)
		if err != nil {
			return nil, fmt.Errorf("list lejatszasi lista esemenyek: %w", err)
		}
		item.Esemeny, item.CsoportName = e, name.String
		list = append(list, item)
	}
	return list, rows.Err()
}
