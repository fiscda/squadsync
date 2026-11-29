-- Lejatszasi lista (#23, ADR-0006): an Esemeny's Spotify playlist on the
-- owner account and the Dalok Resztvevok add to it.

-- The Esemeny's playlist, once Spotify created it. No row means none yet
-- (being created, or Spotify isn't set up). The playlist is never deleted
-- on Spotify, even when the Esemeny is Elmaradt or the Kiegeszito is off.
CREATE TABLE lejatszasi_lista (
    esemeny_id   TEXT PRIMARY KEY REFERENCES esemeny (id) ON DELETE CASCADE,
    playlist_id  TEXT NOT NULL,
    playlist_url TEXT NOT NULL,
    created_at   TEXT NOT NULL -- RFC 3339, UTC
) STRICT;

-- A Dal: one Spotify track on the Esemeny's Lejatszasi lista. Dalok are
-- content, not claims: they stay when their adder drops out.
CREATE TABLE dal (
    id          TEXT PRIMARY KEY,
    esemeny_id  TEXT NOT NULL REFERENCES esemeny (id) ON DELETE CASCADE,
    -- The Spotify track id (22 base62 characters).
    track_id    TEXT NOT NULL,
    -- The track's name and artists from Spotify, '' until known.
    cim         TEXT NOT NULL DEFAULT '',
    eloadok     TEXT NOT NULL DEFAULT '',
    -- Who added it: they and the Szervezo may remove it.
    added_by    TEXT NOT NULL REFERENCES felhasznalo (id),
    -- When it was added to the Spotify playlist, NULL until then.
    felkerult_at TEXT, -- RFC 3339, UTC
    created_at  TEXT NOT NULL -- RFC 3339, UTC
) STRICT;

-- A track is on an Esemeny's list at most once.
CREATE UNIQUE INDEX dal_esemeny_track ON dal (esemeny_id, track_id);
