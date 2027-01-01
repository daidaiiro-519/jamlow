package rules

// Review tells when Claude last looked for ways to work better.
type Review struct {
	At int64 `json:"at"`
}

// Improve is what an item for working better rests on. Such an item was found
// in the data of the work, and is decided and built like every other one.
type Improve struct {
	Data  string `json:"data"`
	Proof Proof  `json:"proof"`
	// Since is when the change came into use, from which on its effect is counted.
	Since int64 `json:"since,omitempty"`
	// Of is the work that used far more than usual, where the proposal comes from one.
	Of string `json:"of,omitempty"`
	// Tried is the change of a look back that proved itself, where it comes from one.
	Tried string `json:"tried,omitempty"`
}

// Proof are the figures a proposal rests on, the last of them the one to change.
type Proof struct {
	Unit string   `json:"unit"`
	Rows []Figure `json:"rows"`
	Rest string   `json:"rest,omitempty"`
}

// Figure is one number and what it counts.
type Figure struct {
	Name string  `json:"name"`
	N    float64 `json:"n"`
}
