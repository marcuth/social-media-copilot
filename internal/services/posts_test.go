package services

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/marcuth/social-media-copilot/internal/db"
	"github.com/marcuth/social-media-copilot/internal/models"
)

func setup(t *testing.T) (*ProfileService, *PostService, models.Profile) {
	t.Helper()
	conn, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	profiles := &ProfileService{DB: conn}
	posts := &PostService{DB: conn}
	p, err := profiles.SaveProfile(models.Profile{
		Name: "Canal",
		Platforms: []models.ProfilePlatform{
			{Platform: "youtube", Handle: "@canal"},
			{Platform: "tiktok"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return profiles, posts, p
}

func str(s string) *string { return &s }

func newPost(t *testing.T, s *PostService, profileID int64, title, at string, platforms ...string) models.Post {
	t.Helper()
	p := models.Post{ProfileID: profileID, Title: title}
	if at != "" {
		p.ScheduledAt = str(at)
	}
	for _, id := range platforms {
		p.Platforms = append(p.Platforms, models.PostPlatform{Platform: id})
	}
	saved, err := s.SavePost(p)
	if err != nil {
		t.Fatal(err)
	}
	return saved
}

func TestSavePostRejectsPlatformOutsideProfile(t *testing.T) {
	_, posts, profile := setup(t)
	_, err := posts.SavePost(models.Post{
		ProfileID: profile.ID,
		Title:     "x",
		Platforms: []models.PostPlatform{{Platform: "instagram"}},
	})
	if err == nil || !strings.Contains(err.Error(), "Instagram") {
		t.Fatalf("want error about Instagram, got %v", err)
	}
}

func TestSavePostKeepsPlatformStateAndTags(t *testing.T) {
	_, posts, profile := setup(t)
	p := newPost(t, posts, profile.ID, "Post", "2026-11-20T10:00", "youtube", "tiktok")
	if _, err := posts.SetPlatformStatus(p.ID, "youtube", "published", "https://y.t/1"); err != nil {
		t.Fatal(err)
	}
	p, _ = posts.GetPost(p.ID)
	p.Tags = []string{" go ", "Go", "", "vue"}
	p.Platforms = []models.PostPlatform{{Platform: "youtube"}}
	p, err := posts.SavePost(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Platforms) != 1 || p.Platforms[0].Status != "published" || p.Platforms[0].URL != "https://y.t/1" {
		t.Fatalf("platform state lost: %+v", p.Platforms)
	}
	if strings.Join(p.Tags, ",") != "go,vue" {
		t.Fatalf("tags not cleaned: %v", p.Tags)
	}
}

func TestPlatformStatusPublishesPost(t *testing.T) {
	_, posts, profile := setup(t)
	p := newPost(t, posts, profile.ID, "Post", "2026-11-20T10:00", "youtube", "tiktok")
	p, _ = posts.SetPlatformStatus(p.ID, "youtube", "published", "")
	if p.Status == "published" {
		t.Fatal("published too early")
	}
	p, _ = posts.SetPlatformStatus(p.ID, "tiktok", "skipped", "")
	if p.Status != "published" || p.PublishedAt == nil {
		t.Fatalf("want published, got %s", p.Status)
	}
}

func TestPostponeByDays(t *testing.T) {
	_, posts, profile := setup(t)
	p := newPost(t, posts, profile.ID, "A", "2026-11-20T10:00")
	res, err := posts.Postpone(models.PostponeRequest{PostID: p.ID, Mode: "days", Days: 3, Reason: "gripe"})
	if err != nil {
		t.Fatal(err)
	}
	if *res.Post.ScheduledAt != "2026-11-23T10:00" || res.Post.PostponeCount != 1 || res.MovedCount != 1 {
		t.Fatalf("unexpected result: %+v", res)
	}
	hist, _ := posts.ListPostponements(p.ID)
	if len(hist) != 1 || *hist[0].FromAt != "2026-11-20T10:00" || hist[0].Reason != "gripe" {
		t.Fatalf("history: %+v", hist)
	}
}

func TestPostponeCascadeShiftsLaterPostsOnly(t *testing.T) {
	profiles, posts, profile := setup(t)
	before := newPost(t, posts, profile.ID, "antes", "2026-11-19T10:00")
	target := newPost(t, posts, profile.ID, "alvo", "2026-11-20T10:00")
	sameDay := newPost(t, posts, profile.ID, "mesmo dia", "2026-11-20T18:00")
	after := newPost(t, posts, profile.ID, "depois", "2026-11-22T09:00")
	done := newPost(t, posts, profile.ID, "publicado", "2026-11-25T09:00")
	if _, err := posts.UpdateStatus(done.ID, "published"); err != nil {
		t.Fatal(err)
	}
	other, _ := profiles.SaveProfile(models.Profile{Name: "Outro"})
	otherPost := newPost(t, posts, other.ID, "outro perfil", "2026-11-21T10:00")

	res, err := posts.Postpone(models.PostponeRequest{PostID: target.ID, Mode: "days", Days: 2, Cascade: true})
	if err != nil {
		t.Fatal(err)
	}
	if res.MovedCount != 3 {
		t.Fatalf("moved %d, want 3", res.MovedCount)
	}
	want := map[int64]string{
		before.ID:    "2026-11-19T10:00",
		target.ID:    "2026-11-22T10:00",
		sameDay.ID:   "2026-11-22T18:00",
		after.ID:     "2026-11-24T09:00",
		done.ID:      "2026-11-25T09:00",
		otherPost.ID: "2026-11-21T10:00",
	}
	for id, at := range want {
		p, _ := posts.GetPost(id)
		if *p.ScheduledAt != at {
			t.Errorf("post %q at %s, want %s", p.Title, *p.ScheduledAt, at)
		}
	}
}

func TestPostponeNextFreeDay(t *testing.T) {
	_, posts, profile := setup(t)
	target := newPost(t, posts, profile.ID, "alvo", "2026-11-20T10:00")
	newPost(t, posts, profile.ID, "ocupa 21", "2026-11-21T08:00")
	newPost(t, posts, profile.ID, "ocupa 22", "2026-11-22T20:00")
	res, err := posts.Postpone(models.PostponeRequest{PostID: target.ID, Mode: "next_free"})
	if err != nil {
		t.Fatal(err)
	}
	if *res.Post.ScheduledAt != "2026-11-23T10:00" {
		t.Fatalf("got %s", *res.Post.ScheduledAt)
	}
}

func TestPostponeDateRequiresLaterDate(t *testing.T) {
	_, posts, profile := setup(t)
	p := newPost(t, posts, profile.ID, "A", "2026-11-20T10:00")
	if _, err := posts.Postpone(models.PostponeRequest{PostID: p.ID, Mode: "date", Date: "2026-11-19T10:00"}); err == nil {
		t.Fatal("want error for earlier date")
	}
	unscheduled := newPost(t, posts, profile.ID, "B", "")
	if _, err := posts.Postpone(models.PostponeRequest{PostID: unscheduled.ID, Mode: "days", Days: 1}); err == nil {
		t.Fatal("want error postponing unscheduled post by days")
	}
}

func TestRescheduleLaterCountsAsPostponement(t *testing.T) {
	_, posts, profile := setup(t)
	p := newPost(t, posts, profile.ID, "A", "2026-11-20T10:00")
	p, _ = posts.Reschedule(p.ID, str("2026-11-18T10:00"))
	if p.PostponeCount != 0 {
		t.Fatal("moving earlier must not count")
	}
	p, _ = posts.Reschedule(p.ID, str("2026-11-21T10:00"))
	if p.PostponeCount != 1 {
		t.Fatal("moving later must count")
	}
}

func TestListPostsFilters(t *testing.T) {
	_, posts, profile := setup(t)
	newPost(t, posts, profile.ID, "Vídeo sobre Go", "2026-11-20T10:00", "youtube")
	newPost(t, posts, profile.ID, "Dança", "2026-12-01T10:00", "tiktok")
	newPost(t, posts, profile.ID, "Rascunho", "")

	check := func(f models.PostFilter, want int) {
		t.Helper()
		list, err := posts.ListPosts(f)
		if err != nil {
			t.Fatal(err)
		}
		if len(list) != want {
			t.Errorf("filter %+v: got %d, want %d", f, len(list), want)
		}
	}
	check(models.PostFilter{}, 3)
	check(models.PostFilter{From: "2026-11-01", To: "2026-11-30"}, 1)
	check(models.PostFilter{Platform: "tiktok"}, 1)
	check(models.PostFilter{Unscheduled: true}, 1)
	check(models.PostFilter{Search: "go"}, 1)
}

func addProfile(t *testing.T, s *ProfileService, name string) models.Profile {
	t.Helper()
	p, err := s.SaveProfile(models.Profile{Name: name})
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func share(t *testing.T, s *PostService, p models.Post, with ...int64) models.Post {
	t.Helper()
	p.CollaboratorIDs = with
	saved, err := s.SavePost(p)
	if err != nil {
		t.Fatal(err)
	}
	return saved
}

func TestCrossPostCollaborators(t *testing.T) {
	profiles, posts, owner := setup(t)
	zeca, ana, other := addProfile(t, profiles, "Zeca"), addProfile(t, profiles, "Ana"), addProfile(t, profiles, "Outro")

	base := models.Post{ProfileID: owner.ID, Title: "Collab", ScheduledAt: str("2030-01-10T10:00")}
	for _, bad := range [][]int64{{owner.ID}, {9999}} {
		base.CollaboratorIDs = bad
		if _, err := posts.SavePost(base); err == nil {
			t.Fatalf("colaboradores %v deveriam ser recusados", bad)
		}
	}
	if all, _ := posts.ListPosts(models.PostFilter{}); len(all) != 0 {
		t.Fatalf("post recusado não pode ser gravado: %+v", all)
	}

	saved := share(t, posts, base, zeca.ID, ana.ID, zeca.ID)
	// sem repetição e em ordem alfabética
	if !slices.Equal(saved.CollaboratorIDs, []int64{ana.ID, zeca.ID}) {
		t.Fatalf("colaboradores: %v", saved.CollaboratorIDs)
	}

	for profile, want := range map[int64]int{owner.ID: 1, ana.ID: 1, zeca.ID: 1, other.ID: 0} {
		list, err := posts.ListPosts(models.PostFilter{ProfileID: &profile})
		if err != nil || len(list) != want {
			t.Fatalf("perfil %d: %d posts (%v), esperava %d", profile, len(list), err, want)
		}
		stats, err := posts.GetStats(&profile)
		if err != nil || stats.Total != want {
			t.Fatalf("perfil %d: total %d (%v), esperava %d", profile, stats.Total, err, want)
		}
		// o filtro de perfil combina com os demais sem vazar outros posts
		list, err = posts.ListPosts(models.PostFilter{ProfileID: &profile, Status: "published"})
		if err != nil || len(list) != 0 {
			t.Fatalf("filtro combinado: %v %v", list, err)
		}
	}

	dup, err := posts.DuplicatePost(saved.ID)
	if err != nil || !slices.Equal(dup.CollaboratorIDs, saved.CollaboratorIDs) {
		t.Fatalf("cópia perdeu colaboradores: %v %v", dup.CollaboratorIDs, err)
	}

	if err := profiles.DeleteProfile(ana.ID); err != nil {
		t.Fatal(err)
	}
	got, err := posts.GetPost(saved.ID)
	if err != nil || !slices.Equal(got.CollaboratorIDs, []int64{zeca.ID}) {
		t.Fatalf("excluir o colaborador deve manter o post: %v %v", got.CollaboratorIDs, err)
	}

	got = share(t, posts, got)
	if got.CollaboratorIDs == nil || len(got.CollaboratorIDs) != 0 {
		t.Fatalf("remover colaboradores: %#v", got.CollaboratorIDs)
	}
}

func TestNextFreeDayConsidersEveryParticipant(t *testing.T) {
	profiles, posts, owner := setup(t)
	partner, third := addProfile(t, profiles, "Parceiro"), addProfile(t, profiles, "Terceiro")
	collab := share(t, posts, newPost(t, posts, owner.ID, "Collab", "2030-01-10T10:00"), partner.ID)
	newPost(t, posts, owner.ID, "Do dono", "2030-01-11T10:00")
	newPost(t, posts, partner.ID, "Do parceiro", "2030-01-12T10:00")
	// um post de terceiro em que o dono colabora também ocupa o dia
	share(t, posts, newPost(t, posts, third.ID, "Convite", "2030-01-13T10:00"), owner.ID)
	newPost(t, posts, third.ID, "Alheio", "2030-01-14T10:00")

	res, err := posts.Postpone(models.PostponeRequest{PostID: collab.ID, Mode: "next_free"})
	if err != nil {
		t.Fatal(err)
	}
	if *res.Post.ScheduledAt != "2030-01-14T10:00" {
		t.Fatalf("próximo dia livre: %s", *res.Post.ScheduledAt)
	}
}

func TestCascadeLeavesCollaborationsOfOtherProfiles(t *testing.T) {
	profiles, posts, owner := setup(t)
	partner := addProfile(t, profiles, "Parceiro")
	first := newPost(t, posts, owner.ID, "Primeiro", "2030-01-10T10:00")
	mine := newPost(t, posts, owner.ID, "Meu", "2030-01-12T10:00")
	theirs := share(t, posts, newPost(t, posts, partner.ID, "Deles", "2030-01-13T10:00"), owner.ID)

	res, err := posts.Postpone(models.PostponeRequest{PostID: first.ID, Mode: "days", Days: 2, Cascade: true})
	if err != nil {
		t.Fatal(err)
	}
	a, _ := posts.GetPost(mine.ID)
	b, _ := posts.GetPost(theirs.ID)
	if res.MovedCount != 2 || *a.ScheduledAt != "2030-01-14T10:00" || *b.ScheduledAt != "2030-01-13T10:00" {
		t.Fatalf("cascata: %d %s %s", res.MovedCount, *a.ScheduledAt, *b.ScheduledAt)
	}
}
