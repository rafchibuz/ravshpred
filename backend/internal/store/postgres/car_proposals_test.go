package postgres

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/ravshann/predlozhka/backend/internal/domain"
	"github.com/ravshann/predlozhka/backend/internal/store"
)

func TestCarProposalsAndMerges(t *testing.T) {
	s := testDatabase(t)
	ctx := context.Background()
	ids := []string{}
	for i, login := range []string{"alice", "bob", "steel", "ravshann", "owner"} {
		u, err := s.UpsertTwitchUser(ctx, fmt.Sprint(i+1), login, login, "")
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, u.ID)
	}
	a := domain.Nominee{ID: "car:a", Login: "BMW 5 — Стил"}
	b := domain.Nominee{ID: "car:b", Login: "БМВ 5 Стила"}
	c := domain.Nominee{ID: "car:c", Login: "BMW M5 E60 — Стил"}
	vote := func(i int, n domain.Nominee) {
		t.Helper()
		if err := s.Nominate(ctx, ids[i], "car", n, i == 2 || i == 3); err != nil {
			t.Fatal(err)
		}
	}
	vote(0, a)
	vote(1, b)
	vote(2, a)
	vote(3, b)
	vote(4, c)
	vote(2, domain.Nominee{ID: a.ID, Login: "bmw 5 — стил"})
	p, err := s.CarProposals(ctx, "ali", 0)
	if err != nil || len(p) != 1 || p[0].Author != "alice" || p[0].Name != a.Login || p[0].Votes != 1 || p[0].Streamers != 1 {
		t.Fatal(err, p)
	}
	for _, pair := range [][2]string{{a.ID, a.ID}, {a.ID, "car:unknown"}, {a.ID, "meme:b"}} {
		if err := s.MergeCars(ctx, ids[4], pair[0], pair[1]); !errors.Is(err, store.ErrConflict) {
			t.Fatal(err)
		}
	}
	if err := s.MergeCars(ctx, ids[4], a.ID, b.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.MergeCars(ctx, ids[4], b.ID, a.ID); !errors.Is(err, store.ErrConflict) {
		t.Fatal("stale merge", err)
	}
	if err := s.MergeCars(ctx, ids[4], b.ID, c.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = s.pool.Exec(ctx, nominationsSchema); err != nil {
		t.Fatal(err)
	}
	vote(0, a)
	vote(2, b)
	for _, id := range ids {
		m, err := s.MyNominations(ctx, id)
		if err != nil || m["car"] != c.ID {
			t.Fatal(m, err)
		}
	}
	page, err := s.NominationPage(ctx, "car", 0)
	if err != nil || page.Total != 3 || len(page.Leaders) != 1 || page.Merges != 2 {
		t.Fatal(page, err)
	}
	n := page.Leaders[0]
	if n.Votes != 3 || len(n.Streamers) != 2 || n.Login != c.Login {
		t.Fatal(n)
	}
	list, err := s.CarProposals(ctx, "", 0)
	if err != nil || len(list) != 1 || list[0].Author != "owner" {
		t.Fatal(list, err)
	}
	names, err := s.CarSuggestions(ctx, "E60")
	if err != nil || len(names) != 1 || names[0] != c.Login {
		t.Fatal(names, err)
	}
	vote(1, domain.Nominee{ID: "car:new", Login: "Niva"})
	page, err = s.NominationPage(ctx, "car", 0)
	if err != nil || page.Total != 3 || len(page.Leaders) != 2 || page.Leaders[0].Votes != 2 {
		t.Fatal(page, err)
	}
}
