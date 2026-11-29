package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/marcuth/social-media-copilot/internal/db"
	"github.com/marcuth/social-media-copilot/internal/services"
)

type client struct {
	t       *testing.T
	session *mcp.ClientSession
}

func connect(t *testing.T) (client, *services.SkillService) {
	t.Helper()
	conn, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	ctx := context.Background()
	serverSide, clientSide := mcp.NewInMemoryTransports()
	if _, err := New(conn, "test").Connect(ctx, serverSide, nil); err != nil {
		t.Fatal(err)
	}
	session, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil).Connect(ctx, clientSide, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { session.Close() })
	return client{t, session}, &services.SkillService{DB: conn}
}

// call returns the structured result, or the tool's error message.
func (c client) call(name string, args map[string]any) (map[string]any, string) {
	c.t.Helper()
	if args == nil {
		args = map[string]any{}
	}
	res, err := c.session.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		c.t.Fatalf("%s: %v", name, err)
	}
	if res.IsError {
		return nil, res.Content[0].(*mcp.TextContent).Text
	}
	raw, err := json.Marshal(res.StructuredContent)
	if err != nil {
		c.t.Fatal(err)
	}
	out := map[string]any{}
	if err := json.Unmarshal(raw, &out); err != nil {
		c.t.Fatal(err)
	}
	return out, ""
}

func (c client) ok(name string, args map[string]any) map[string]any {
	c.t.Helper()
	out, problem := c.call(name, args)
	if problem != "" {
		c.t.Fatalf("%s: %s", name, problem)
	}
	return out
}

func (c client) fails(name string, args map[string]any, want string) {
	c.t.Helper()
	if _, problem := c.call(name, args); !strings.Contains(problem, want) {
		c.t.Fatalf("%s: esperava erro com %q, veio %q", name, want, problem)
	}
}

func (c client) profile() any {
	c.t.Helper()
	return c.ok("save_profile", map[string]any{
		"name":  "Canal",
		"niche": "tecnologia",
		"platforms": []any{
			map[string]any{"platform": "youtube", "handle": "@canal"},
			map[string]any{"platform": "tiktok", "handle": ""},
		},
	})["id"]
}

func TestToolsAreAnnotatedAndSkipProviders(t *testing.T) {
	c, _ := connect(t)
	list, err := c.session.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Tools) != 15 {
		t.Fatalf("esperava 15 ferramentas, veio %d", len(list.Tools))
	}
	for _, tool := range list.Tools {
		if strings.Contains(tool.Name, "provider") {
			t.Fatalf("provedores guardam chaves de API: %s", tool.Name)
		}
		a := tool.Annotations
		if a == nil || (!a.ReadOnlyHint && a.DestructiveHint == nil) {
			t.Fatalf("%s sem anotações", tool.Name)
		}
	}
}

func TestEmptyDatabaseListsAreValid(t *testing.T) {
	c, _ := connect(t)
	c.ok("get_catalog", nil)
	c.ok("list_profiles", nil)
	c.ok("list_posts", nil)
	c.ok("get_stats", nil)
}

func TestPartialProfileUpdateKeepsOtherFields(t *testing.T) {
	c, _ := connect(t)
	id := c.profile()
	updated := c.ok("save_profile", map[string]any{"id": id, "tone": "direto"})
	if updated["niche"] != "tecnologia" || updated["tone"] != "direto" || len(updated["platforms"].([]any)) != 2 {
		t.Fatalf("perfil alterado indevidamente: %v", updated)
	}
	theme := c.ok("save_theme", map[string]any{"profileId": id, "name": "Go"})
	renamed := c.ok("save_theme", map[string]any{"id": theme["id"], "name": "Golang"})
	if renamed["profileId"] != id || renamed["name"] != "Golang" {
		t.Fatalf("tema: %v", renamed)
	}
	profiles := c.ok("list_profiles", nil)["profiles"].([]any)
	if len(profiles[0].(map[string]any)["themes"].([]any)) != 1 {
		t.Fatalf("temas não listados: %v", profiles)
	}
	c.fails("save_theme", map[string]any{"id": 999, "name": "x"}, "não encontrado")
	c.fails("save_theme", map[string]any{"profileId": 999, "name": "x"}, "não encontrado")
}

func TestPostLifecycle(t *testing.T) {
	c, _ := connect(t)
	profileID := c.profile()
	theme := c.ok("save_theme", map[string]any{"profileId": profileID, "name": "Go"})

	post := c.ok("create_post", map[string]any{
		"profileId": profileID, "title": "Olá", "script": "roteiro", "themeId": theme["id"],
		"scheduledAt": "2030-01-10T09:00",
	})
	if len(post["platforms"].([]any)) != 2 || post["status"] != "idea" || post["format"] != "short" {
		t.Fatalf("padrões do post: %v", post)
	}
	id := post["id"]

	updated := c.ok("update_post", map[string]any{"postId": id, "description": "legenda", "tags": []any{"go"}})
	if updated["script"] != "roteiro" || updated["scheduledAt"] != "2030-01-10T09:00" || updated["themeId"] != theme["id"] {
		t.Fatalf("update_post apagou campos: %v", updated)
	}
	if cleared := c.ok("update_post", map[string]any{"postId": id, "themeId": 0}); cleared["themeId"] != nil {
		t.Fatalf("tema não removido: %v", cleared)
	}
	c.fails("update_post", map[string]any{"postId": id, "platforms": []any{"linkedin"}}, "não tem LinkedIn")

	moved := c.ok("postpone_post", map[string]any{"postId": id, "mode": "days", "days": 2, "reason": "viagem"})
	if moved["post"].(map[string]any)["scheduledAt"] != "2030-01-12T09:00" {
		t.Fatalf("adiamento: %v", moved)
	}
	c.ok("reschedule_post", map[string]any{"postId": id, "scheduledAt": "2030-01-15T10:00"})
	full := c.ok("get_post", map[string]any{"postId": id})
	if len(full["postponements"].([]any)) != 2 {
		t.Fatalf("histórico: %v", full)
	}
	if unscheduled := c.ok("reschedule_post", map[string]any{"postId": id, "scheduledAt": ""}); unscheduled["scheduledAt"] != nil {
		t.Fatalf("data não removida: %v", unscheduled)
	}

	link := "https://youtu.be/x"
	c.ok("set_platform_status", map[string]any{"postId": id, "platform": "youtube", "status": "published", "url": link})
	post = c.ok("set_platform_status", map[string]any{"postId": id, "platform": "youtube", "status": "published"})
	if post["platforms"].([]any)[0].(map[string]any)["url"] != link {
		t.Fatalf("url perdida: %v", post)
	}
	post = c.ok("set_platform_status", map[string]any{"postId": id, "platform": "tiktok", "status": "published"})
	if post["status"] != "published" {
		t.Fatalf("post deveria estar publicado: %v", post)
	}
	if stats := c.ok("get_stats", nil); stats["total"] != float64(1) {
		t.Fatalf("stats: %v", stats)
	}

	c.ok("delete_post", map[string]any{"postId": id})
	c.fails("get_post", map[string]any{"postId": id}, "não encontrado")
	c.fails("delete_post", map[string]any{"postId": id}, "não encontrado")
}

func TestListPostsPaginatesAndOmitsLongTexts(t *testing.T) {
	c, _ := connect(t)
	profileID := c.profile()
	for _, title := range []string{"a", "b", "c"} {
		c.ok("create_post", map[string]any{"profileId": profileID, "title": title, "script": "longo"})
	}
	page := c.ok("list_posts", map[string]any{"limit": 2, "offset": 2})
	posts := page["posts"].([]any)
	if page["total"] != float64(3) || len(posts) != 1 {
		t.Fatalf("paginação: %v", page)
	}
	summary := posts[0].(map[string]any)
	if _, has := summary["script"]; has || summary["hasScript"] != true {
		t.Fatalf("resumo: %v", summary)
	}
	if empty := c.ok("list_posts", map[string]any{"offset": 99}); len(empty["posts"].([]any)) != 0 {
		t.Fatalf("offset além do fim: %v", empty)
	}
}

func TestDisabledSkillsAreHidden(t *testing.T) {
	c, skillSvc := connect(t)
	all := c.ok("list_skills", nil)["skills"].([]any)
	id := all[0].(map[string]any)["id"].(string)
	if text := c.ok("get_skill", map[string]any{"id": id})["text"].(string); text == "" {
		t.Fatal("skill vazia")
	}
	if err := skillSvc.SetSkillEnabled(id, false); err != nil {
		t.Fatal(err)
	}
	if left := c.ok("list_skills", nil)["skills"].([]any); len(left) != len(all)-1 {
		t.Fatalf("skill desligada ainda listada: %d de %d", len(left), len(all))
	}
	c.fails("get_skill", map[string]any{"id": id}, "desligada")
}

func TestOpenDatabaseNeverCreatesOrMigrates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.db")
	if _, err := OpenDatabase(path); err == nil || !strings.Contains(err.Error(), "não encontrado") {
		t.Fatalf("banco ausente: %v", err)
	}
	conn, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	conn.Close()
	conn, err = OpenDatabase(path)
	if err != nil {
		t.Fatalf("banco atual: %v", err)
	}
	if _, err := conn.Exec(`PRAGMA user_version = 1`); err != nil {
		t.Fatal(err)
	}
	conn.Close()
	if _, err := OpenDatabase(path); err == nil || !strings.Contains(err.Error(), "versão 1") {
		t.Fatalf("schema antigo: %v", err)
	}
	if version, _ := db.ReadVersion(path); version != 1 {
		t.Fatalf("o banco foi migrado para %d", version)
	}
}

func TestCrossPost(t *testing.T) {
	c, _ := connect(t)
	create := func(name string) float64 {
		t.Helper()
		out := c.ok("save_profile", map[string]any{"name": name, "platforms": []any{map[string]any{"platform": "youtube", "handle": "@" + name}}})
		return out["id"].(float64)
	}
	owner, partner := create("dono"), create("parceiro")

	post := c.ok("create_post", map[string]any{"profileId": owner, "title": "Collab", "collaboratorIds": []any{partner}})
	id := post["id"]
	want := fmt.Sprint([]any{partner})
	if got := fmt.Sprint(post["collaboratorIds"]); got != want {
		t.Fatalf("colaboradores ao criar: %s", got)
	}

	list := c.ok("list_posts", map[string]any{"profileId": partner})
	items := list["posts"].([]any)
	if len(items) != 1 || fmt.Sprint(items[0].(map[string]any)["collaboratorIds"]) != want {
		t.Fatalf("lista do colaborador: %v", list)
	}

	// editar outro campo mantém os colaboradores
	post = c.ok("update_post", map[string]any{"postId": id, "notes": "ok"})
	if got := fmt.Sprint(post["collaboratorIds"]); got != want {
		t.Fatalf("colaboradores perdidos: %s", got)
	}
	c.fails("update_post", map[string]any{"postId": id, "collaboratorIds": []any{owner}}, "dono")
	post = c.ok("update_post", map[string]any{"postId": id, "collaboratorIds": []any{}})
	if len(post["collaboratorIds"].([]any)) != 0 {
		t.Fatalf("remover colaboradores: %v", post["collaboratorIds"])
	}
}
