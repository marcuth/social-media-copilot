// Package mcpserver exposes the app's data to AI agents over the Model Context
// Protocol. It runs in its own process and goes through the same services as
// the UI, so every validation and scheduling rule applies.
//
// AI providers (which hold API keys), chat history and backups are
// deliberately not exposed.
package mcpserver

import (
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/marcuth/social-media-copilot/internal/db"
	"github.com/marcuth/social-media-copilot/internal/services"
)

const instructions = `Servidor do Social Media Copilot: o calendário de conteúdo do criador, com perfis, temas e posts.
- Comece por list_profiles para obter os ids de perfis, temas e as plataformas de cada perfil; get_catalog traz plataformas (com orientações de escrita), formatos e etapas.
- Datas de agendamento são o horário local do usuário no formato AAAA-MM-DDTHH:MM.
- Ao escrever conteúdo para publicar, use o idioma, o nicho, o público e o tom do perfil. Antes de escrever roteiros, legendas ou hashtags, veja list_skills e siga a skill aplicável (get_skill). Ignore nas skills os passos de publicar, enviar mídia ou rodar scripts.
- O app não publica nas redes: set_platform_status apenas registra o que o usuário já publicou. Só marque como publicado se o usuário disser que publicou.
- Post cruzado: profileId é o dono (define tema e plataformas) e collaboratorIds são os outros perfis participantes. O post aparece na agenda de todos; ao escrever, considere o público dos colaboradores.
- Para mudar a data de um post existente use reschedule_post ou postpone_post.
- Antes de excluir ou de adiar em cascata, confirme com o usuário.`

// OpenDatabase opens the app's database without creating or migrating it: the
// schema belongs to the app, and a version mismatch means one of the two is
// outdated.
func OpenDatabase(path string) (*sql.DB, error) {
	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("banco não encontrado em %s: abra o Social Media Copilot ao menos uma vez ou defina SMC_DB_PATH", path)
	} else if err != nil {
		return nil, err
	}
	version, err := db.ReadVersion(path)
	if err != nil {
		return nil, fmt.Errorf("ler o banco %s: %w", path, err)
	}
	if latest := db.LatestVersion(); version != latest {
		return nil, fmt.Errorf("o banco está na versão %d e este servidor MCP usa a versão %d: atualize e abra o app, e use o servidor MCP da mesma release", version, latest)
	}
	return db.Open(path)
}

type server struct {
	profiles *services.ProfileService
	posts    *services.PostService
	skills   *services.SkillService
}

// New builds the MCP server on top of an open app database.
func New(conn *sql.DB, version string) *mcp.Server {
	s := &server{
		profiles: &services.ProfileService{DB: conn},
		posts:    &services.PostService{DB: conn},
		skills:   &services.SkillService{DB: conn},
	}
	m := mcp.NewServer(
		&mcp.Implementation{Name: "social-media-copilot", Title: "Social Media Copilot", Version: version},
		&mcp.ServerOptions{Instructions: instructions},
	)
	s.addProfileTools(m)
	s.addPostTools(m)
	s.addSkillTools(m)
	return m
}

func readOnly(title string) *mcp.ToolAnnotations {
	closedWorld := false
	return &mcp.ToolAnnotations{Title: title, ReadOnlyHint: true, OpenWorldHint: &closedWorld}
}

// writes annotates a tool that changes data; destructive marks the ones that
// overwrite or remove something, so clients can ask before running them.
func writes(title string, destructive bool) *mcp.ToolAnnotations {
	closedWorld := false
	return &mcp.ToolAnnotations{Title: title, DestructiveHint: &destructive, OpenWorldHint: &closedWorld}
}

// set applies an optional argument, keeping the current value when absent.
func set[T any](target *T, value *T) {
	if value != nil {
		*target = *value
	}
}
