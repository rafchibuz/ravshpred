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
		if err = s.Nominate(ctx, user.ID, "viewer", domain.Nominee{ID: id, Login: "test" + id}, false); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 2; i++ {
		if err := s.Nominate(ctx, first, "viewer", domain.Nominee{ID: "2", Login: "test2"}, false); err != nil {
			t.Fatal(err)
		}
	}
	streamer, err := s.UpsertTwitchUser(ctx, "77", "ravshann", "RavshanN", "")
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Nominate(ctx, streamer.ID, "viewer", domain.Nominee{ID: "6", Login: "test6"}, true); err != nil {
		t.Fatal(err)
	}
	result := []domain.Nomination{{Key: "viewer"}}
	if err := s.NominationLeaders(ctx, result); err != nil {
		t.Fatal(err)
	}
	if result[0].Choice == nil || result[0].Choice.ID != "6" || result[0].Total != 6 || len(result[0].Leaders) != 4 || result[0].Leaders[0].Votes != 2 {
		t.Fatal(result)
	}
	mine, err := s.MyNominations(ctx, first)
	if err != nil || mine["viewer"] != "test2" {
		t.Fatal(mine, err)
	}
}

func TestFindChatters(t *testing.T) {
	s := testDatabase(t)
	ctx := context.Background()
	if _, err := s.pool.Exec(ctx, `INSERT INTO twitch_rating_snapshots VALUES('all:2026',now(),'{}');
 INSERT INTO twitch_rating_snapshot_entries VALUES
 ('all:2026','5','{"login":"Cat_123","rank":505}'),('all:2026','6','{"login":"CatX"}')`); err != nil {
		t.Fatal(err)
	}
	list, err := s.FindChatters(ctx, "cat_")
	if err != nil || len(list) != 1 || list[0].ID != "5" {
		t.Fatal(list, err)
	}
	if n, err := s.Chatter(ctx, "5"); err != nil || n.Login != "cat_123" {
		t.Fatal(n, err)
	}
	if n, err := s.Chatter(ctx, "11"); err != nil || n.ID != "" {
		t.Fatal(n, err)
	}
}
