-- Autok as a need: the Szervezo says how many Autok the Esemeny needs (its
-- Autoigeny), and each Resztvevo answers whether they can bring one (an
-- Autovalasz). An answer is a pledge, not an Auto: seats are offered as
-- before.
CREATE TABLE autoigeny (
    esemeny_id TEXT PRIMARY KEY REFERENCES esemeny (id) ON DELETE CASCADE,
    -- 0 means no need is set.
    darab      INTEGER NOT NULL CHECK (darab >= 0),
    updated_at TEXT NOT NULL -- RFC 3339, UTC
) STRICT;

CREATE TABLE autovalasz (
    esemeny_id     TEXT NOT NULL REFERENCES esemeny (id) ON DELETE CASCADE,
    felhasznalo_id TEXT NOT NULL REFERENCES felhasznalo (id),
    -- 1: they can bring an Auto, 0: they can't.
    hoz            INTEGER NOT NULL CHECK (hoz IN (0, 1)),
    updated_at     TEXT NOT NULL, -- RFC 3339, UTC
    PRIMARY KEY (esemeny_id, felhasznalo_id)
) STRICT;

CREATE INDEX autovalasz_felhasznalo_id ON autovalasz (felhasznalo_id);
