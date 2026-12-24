package domain

type Nominee struct {
	ID     string `json:"id"`
	Login  string `json:"login"`
	Avatar string `json:"avatar"`
	Votes  int    `json:"votes"`
}

type Nomination struct {
	Choice  *Nominee  `json:"choice,omitempty"`
	Hint    string    `json:"hint,omitempty"`
	Key     string    `json:"key"`
	Title   string    `json:"title"`
	Total   int       `json:"total"`
	Leaders []Nominee `json:"leaders"`
}
