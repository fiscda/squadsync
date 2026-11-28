package domain

import "time"

// Etkezes is one meal of an Esemeny's Kaja ("Szombat vacsora").
type Etkezes struct {
	ID        string
	EsemenyID string
	Name      string
	// Position is its place in the Szervezo's order, 0-based.
	Position  int
	CreatedAt time.Time
}

// Javaslat is a dish suggested for an Etkezes.
type Javaslat struct {
	ID        string
	EtkezesID string
	EsemenyID string
	Name      string
	Note      string
	// AddedBy is the Felhasznalo who added it; they and the Szervezo may
	// delete it.
	AddedBy string
	// AddedByName is filled in by reads, for showing.
	AddedByName string
	// Nyertes marks the Etkezes's winner.
	Nyertes   bool
	CreatedAt time.Time
}

// Szavazat is the backing of a Javaslat by a Resztvevo, or by a Tag for
// their name-only Vendeg.
type Szavazat struct {
	JavaslatID string
	Holder     ClaimHolder
	// Name is the holder's name, for showing.
	Name string
}
