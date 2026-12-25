package postgres

import (
	"context"
	"errors"
	"testing"

	"github.com/ravshann/predlozhka/backend/internal/domain"
	"github.com/ravshann/predlozhka/backend/internal/store"
)

func TestModerateNominee(t *testing.T) {
	s := testDatabase(t)
	ctx := context.Background()
	n := domain.Nominee{ID: "42", Login: "guest"}
	other := domain.Nominee{ID: "43", Login: "second"}
	for _, v := range []domain.Nominee{n, other} {
		u, err := s.UpsertTwitchUser(ctx, v.ID, v.Login, v.Login, "")
		if err != nil {
			t.Fatal(err)
		}
		for _, key := range []string{"viewer", "donor"} {
			if err = s.Nominate(ctx, u.ID, key, v, false); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := s.ModerateNominee(ctx, "fail", n.ID, "", true); !errors.Is(err, store.ErrConflict) {
		t.Fatal(err)
	}
	if err := s.ModerateNominee(ctx, "viewer", n.ID, "new label", true); err != nil {
		t.Fatal(err)
	}
	list, err := s.ManagedNominees(ctx, "viewer", "label", 0)
	if err != nil || len(list) != 1 || !list[0].Hidden || list[0].Original != n.Login {
		t.Fatal(list, err)
	}
	u, err := s.UpsertTwitchUser(ctx, "44", "third", "third", "")
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Nominate(ctx, u.ID, "viewer", n, true); !errors.Is(err, store.ErrConflict) {
		t.Fatal(err)
	}
	results := []domain.Nomination{{Key: "viewer"}, {Key: "donor"}}
	if err = s.NominationLeaders(ctx, results); err != nil || results[0].Total != 1 || len(results[0].Leaders) != 1 || results[0].Leaders[0].ID != other.ID || results[1].Total != 2 || results[1].Leaders[0].Login != "guest" {
		t.Fatal(results, err)
	}
	if err = s.ModerateNominee(ctx, "viewer", n.ID, "new label", false); err != nil {
		t.Fatal(err)
	}
	page, err := s.NominationPage(ctx, "viewer", 0)
	if err != nil || page.Total != 2 || len(page.Leaders) != 2 || page.Leaders[0].Login != "new label" {
		t.Fatal(page, err)
	}
}
