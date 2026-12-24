package postgres

import (
	"context"
	"fmt"
	"github.com/ravshann/predlozhka/backend/internal/domain"
	"testing"
)

func TestNominationChangesAndTopFour(t *testing.T) {
	s := testDatabase(t)
	ctx := context.Background()
	var first string
	for i := 1; i <= 6; i++ {
		id := fmt.Sprint(i)
		user, err := s.UpsertTwitchUser(ctx, id, "test"+id, "Test", "")
		if err != nil {
			t.Fatal(err)
		}
		if i == 1 {
			first = user.ID
		}
		if err = s.Nominate(ctx, user.ID, "viewer", domain.Nominee{ID: id, Login: "test" + id}); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 2; i++ {
		if err := s.Nominate(ctx, first, "viewer", domain.Nominee{ID: "2", Login: "test2"}); err != nil {
			t.Fatal(err)
		}
	}
	result := []domain.Nomination{{Key: "viewer"}}
	if err := s.NominationLeaders(ctx, result); err != nil {
		t.Fatal(err)
	}
	if result[0].Total != 6 || len(result[0].Leaders) != 4 || result[0].Leaders[0].Votes != 2 {
		t.Fatal(result)
	}
	mine, err := s.MyNominations(ctx, first)
	if err != nil || mine["viewer"] != "test2" {
		t.Fatal(mine, err)
	}
}
