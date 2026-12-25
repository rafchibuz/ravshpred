package domain

type StreamerVote struct {
	Login  string `json:"login"`
	Avatar string `json:"avatar"`
}

type Nominee struct {
	ID        string         `json:"id"`
	Login     string         `json:"login"`
	Avatar    string         `json:"avatar"`
	Votes     int            `json:"votes"`
	URL       string         `json:"url,omitempty"`
	Channel   string         `json:"channel,omitempty"`
	Streamers []StreamerVote `json:"streamers,omitempty"`
}

type Nomination struct {
	Kind    string    `json:"kind"`
	Hint    string    `json:"hint"`
	Key     string    `json:"key"`
	Title   string    `json:"title"`
	Total   int       `json:"total"`
	More    bool      `json:"more"`
	Leaders []Nominee `json:"leaders"`
}
