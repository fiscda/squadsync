-- Kaja: Etkezesek (meals), their Javaslatok (suggested dishes) and the
-- Szavazas (approval backings) on them.
CREATE TABLE etkezes (
    id         TEXT PRIMARY KEY,
    esemeny_id TEXT NOT NULL REFERENCES esemeny (id) ON DELETE CASCADE,
    name       TEXT NOT NULL,
    -- The Szervezo's order, 0-based.
    position   INTEGER NOT NULL CHECK (position >= 0),
    created_at TEXT NOT NULL -- RFC 3339, UTC
) STRICT;

CREATE INDEX etkezes_esemeny_id ON etkezes (esemeny_id);

-- A Javaslat is content, not a claim: it stays when its adder drops out.
CREATE TABLE javaslat (
    id         TEXT PRIMARY KEY,
    etkezes_id TEXT NOT NULL REFERENCES etkezes (id) ON DELETE CASCADE,
    name       TEXT NOT NULL,
    note       TEXT NOT NULL DEFAULT '',
    -- Who added it: they and the Szervezo may delete it.
    added_by   TEXT NOT NULL REFERENCES felhasznalo (id),
    -- 1 for the Etkezes's winner, chosen by the Szervezo.
    nyertes    INTEGER NOT NULL DEFAULT 0 CHECK (nyertes IN (0, 1)),
    created_at TEXT NOT NULL -- RFC 3339, UTC
) STRICT;

CREATE INDEX javaslat_etkezes_id ON javaslat (etkezes_id);
CREATE UNIQUE INDEX javaslat_nyertes ON javaslat (etkezes_id) WHERE nyertes = 1;

-- A Szavazat: a Resztvevo (felhasznalo_id), or a Tag for their name-only
-- Vendeg (vendeg_id), backs a Javaslat. Exactly one of the two is set, and
-- each holder backs a Javaslat at most once.
CREATE TABLE javaslat_szavazat (
    javaslat_id    TEXT NOT NULL REFERENCES javaslat (id) ON DELETE CASCADE,
    felhasznalo_id TEXT REFERENCES felhasznalo (id),
    vendeg_id      TEXT REFERENCES vendeg (id) ON DELETE CASCADE,
    created_at     TEXT NOT NULL, -- RFC 3339, UTC
    CHECK ((felhasznalo_id IS NULL) <> (vendeg_id IS NULL))
) STRICT;

CREATE INDEX javaslat_szavazat_javaslat_id ON javaslat_szavazat (javaslat_id);
CREATE UNIQUE INDEX javaslat_szavazat_felhasznalo
    ON javaslat_szavazat (javaslat_id, felhasznalo_id) WHERE felhasznalo_id IS NOT NULL;
CREATE UNIQUE INDEX javaslat_szavazat_vendeg
    ON javaslat_szavazat (javaslat_id, vendeg_id) WHERE vendeg_id IS NOT NULL;
