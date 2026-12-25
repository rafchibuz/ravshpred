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
	if result[0].Total != 6 || len(result[0].Leaders) != 4 || result[0].Leaders[0].Votes != 2 {
		t.Fatal(result)
	}
	page, err := s.NominationPage(ctx, "viewer", 4)
	if err != nil || len(page.Leaders) != 1 || page.Leaders[0].ID != "6" || len(page.Leaders[0].Streamers) != 1 || !result[0].More {
		t.Fatal(page, err)
	}
	mine, err := s.MyNominations(ctx, first)
	if err != nil || mine["viewer"] != "2" {
		t.Fatal(mine, err)
	}
}

func TestStreamerBallotsAndSuggestions(t *testing.T) {
	s := testDatabase(t)
	ctx := context.Background()
	n := domain.Nominee{ID: "streamer:new_star", Login: "new_star", URL: "https://example.org", Channel: "New"}
	for i, login := range []string{"ravshann", "steel", "guest"} {
		u, err := s.UpsertTwitchUser(ctx, fmt.Sprint(i+100), login, login, "https://images.example.org/"+login)
		if err != nil {
			t.Fatal(err)
		}
		if err = s.Nominate(ctx, u.ID, "gta", n, i < 2); err != nil {
			t.Fatal(err)
		}
		if i == 1 {
			p, err := s.NominationPage(ctx, "gta", 0)
			if err != nil || len(p.Leaders) != 1 || p.Total != 0 || len(p.Leaders[0].Streamers) != 2 || p.Leaders[0].Streamers[0].Avatar == "" {
				t.Fatal(p, err)
			}
		}
	}
	if _, err := s.pool.Exec(ctx, nominationsSchema); err != nil {
		t.Fatal(err)
	}
	p, err := s.NominationPage(ctx, "gta", 0)
	if err != nil || p.Total != 1 || len(p.Leaders) != 1 || len(p.Leaders[0].Streamers) != 2 || p.Leaders[0].Votes != 1 || p.Leaders[0].Channel != "New" {
		t.Fatal(p, err)
	}
	list, err := s.StreamerSuggestions(ctx, "new_")
	if err != nil || len(list) != 1 || list[0] != "new_star" {
		t.Fatal(list, err)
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
	list, err := s.FindChatters(ctx, "cat_", "viewer")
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

func TestBallotBeforeFirstAnnualSnapshot(t *testing.T) {
	s := testDatabase(t)
	ctx := context.Background()
	_, err := s.pool.Exec(ctx, `INSERT INTO twitch_rating_snapshots VALUES ('all:all',now(),'{}'),('all:2026',now(),'{}');
 INSERT INTO twitch_rating_snapshot_entries VALUES
 ('all:all','1','{"login":"cat_one","last_activity":"2025-12-31T21:00:00Z"}'),
 ('all:all','2','{"login":"cat_two","last_activity":"2025-12-31T20:59:59Z"}'),
 ('all:all','3','{"login":"cat_three","last_activity":"2026-12-31T21:00:00Z"}')`)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"1", "4"} {
		list, err := s.FindChatters(ctx, "cat_", "viewer")
		if err != nil || len(list) != 1 || list[0].ID != id {
			t.Fatal(list, err)
		}
		for _, uid := range []string{"1", "2", "3", "4"} {
			n, err := s.Chatter(ctx, uid)
			if err != nil || (uid == id) != (n.ID == uid) {
				t.Fatal(n, err)
			}
		}
		if id == "1" {
			_, err = s.pool.Exec(ctx, `INSERT INTO twitch_rating_snapshot_entries VALUES ('all:2026','4','{"login":"cat_four"}')`)
			if err != nil {
				t.Fatal(err)
			}
		}
	}
}

func TestExcludedViewerTotals(t *testing.T) {
	s := testDatabase(t)
	ctx := context.Background()
	for i, login := range []string{"steel", "anarabdullaev", "ivathe", "guest"} {
		id := fmt.Sprint(i + 1)
		user, err := s.UpsertTwitchUser(ctx, id, login, login, "")
		if err != nil {
			t.Fatal(err)
		}
		for _, key := range []string{"viewer", "fail"} {
			if err := s.Nominate(ctx, user.ID, key, domain.Nominee{ID: id, Login: login}, false); err != nil {
				t.Fatal(err)
			}
		}
	}
	for key, count := range map[string]int{"viewer": 2, "fail": 1} {
		page, err := s.NominationPage(ctx, key, 0)
		if err != nil || page.Total != count || len(page.Leaders) != count || page.Leaders[count-1].Login != "guest" {
			t.Fatal(page, err)
		}
	}
}
