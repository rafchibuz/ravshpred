package domain

var StreamerPool = []string{"ravshann", "steel", "renatko", "tadzh", "dedadam", "beton011", "murobenzoo", "dankzlv", "vitollo_13", "blslan", "tengoone"}

func ExcludedViewers(category string) []string {
	logins := append([]string{"anarabdullaev"}, StreamerPool...)
	if category == "fail" {
		logins = append(logins, "ivathe")
	}
	return logins
}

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

type CarProposal struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Author    string `json:"author"`
	Votes     int    `json:"votes"`
	Streamers int    `json:"streamers"`
}

type Nomination struct {
	Merges  int       `json:"merges,omitempty"`
	Kind    string    `json:"kind"`
	Hint    string    `json:"hint"`
	Key     string    `json:"key"`
	Title   string    `json:"title"`
	Total   int       `json:"total"`
	More    bool      `json:"more"`
	Leaders []Nominee `json:"leaders"`
}

type ManagedNominee struct {
	ID       string `json:"id"`
	Original string `json:"original"`
	Label    string `json:"label"`
	Hidden   bool   `json:"hidden"`
	Votes    int    `json:"votes"`
}
