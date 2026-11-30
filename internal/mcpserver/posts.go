package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/marcuth/social-media-copilot/internal/models"
)

const (
	defaultListLimit = 50
	maxListLimit     = 200
)

type listPostsInput struct {
	ProfileID   *int64 `json:"profileId,omitempty" jsonschema:"posts do perfil, incluindo aqueles em que ele é colaborador"`
	ThemeID     *int64 `json:"themeId,omitempty"`
	Status      string `json:"status,omitempty" jsonschema:"etapa: idea, scripting, production, editing, ready ou published"`
	Platform    string `json:"platform,omitempty" jsonschema:"id da plataforma, ex.: youtube"`
	From        string `json:"from,omitempty" jsonschema:"data inicial inclusiva, AAAA-MM-DD"`
	To          string `json:"to,omitempty" jsonschema:"data final inclusiva, AAAA-MM-DD"`
	Search      string `json:"search,omitempty" jsonschema:"texto buscado no título, descrição, roteiro e notas"`
	Unscheduled bool   `json:"unscheduled,omitempty" jsonschema:"somente posts sem data"`
	Limit       int    `json:"limit,omitempty" jsonschema:"máximo de posts (padrão 50, até 200)"`
	Offset      int    `json:"offset,omitempty" jsonschema:"quantos posts pular, para paginar"`
}

// postSummary leaves out the long texts so listing a whole calendar stays small.
type postSummary struct {
	ID              int64                 `json:"id"`
	ProfileID       int64                 `json:"profileId"`
	CollaboratorIDs []int64               `json:"collaboratorIds"`
	ThemeID         *int64                `json:"themeId"`
	Title           string                `json:"title"`
	Format          string                `json:"format"`
	Status          string                `json:"status"`
	ScheduledAt     *string               `json:"scheduledAt"`
	PublishedAt     *string               `json:"publishedAt"`
	PostponeCount   int                   `json:"postponeCount"`
	HasScript       bool                  `json:"hasScript"`
	Platforms       []models.PostPlatform `json:"platforms"`
}

type listPostsOutput struct {
	Total int           `json:"total" jsonschema:"total de posts que atendem ao filtro"`
	Posts []postSummary `json:"posts"`
}

type postIDInput struct {
	PostID int64 `json:"postId"`
}

type getPostOutput struct {
	Post          models.Post           `json:"post"`
	Postponements []models.Postponement `json:"postponements"`
}

// postFields are the editable fields shared by create_post and update_post.
type postFields struct {
	Title       *string   `json:"title,omitempty"`
	Description *string   `json:"description,omitempty" jsonschema:"descrição ou legenda"`
	Script      *string   `json:"script,omitempty" jsonschema:"roteiro em Markdown"`
	Notes       *string   `json:"notes,omitempty"`
	Tags        *[]string `json:"tags,omitempty" jsonschema:"substitui todas as tags"`
	Hashtags    *[]string `json:"hashtags,omitempty" jsonschema:"substitui todas as hashtags"`
	Format      *string   `json:"format,omitempty" jsonschema:"short, video, live, carousel, image, story ou text"`
	Status      *string   `json:"status,omitempty" jsonschema:"etapa: idea, scripting, production, editing, ready ou published"`
	ThemeID     *int64    `json:"themeId,omitempty" jsonschema:"tema do perfil do post; 0 remove o tema"`
	Platforms   *[]string `json:"platforms,omitempty" jsonschema:"ids das plataformas, todas configuradas no perfil"`
	// CollaboratorIDs turns the post into a cross-post.
	CollaboratorIDs *[]int64 `json:"collaboratorIds,omitempty" jsonschema:"ids de outros perfis que colaboram no post (post cruzado); substitui a lista; [] remove todos"`
}

type createPostInput struct {
	ProfileID   int64  `json:"profileId"`
	ScheduledAt string `json:"scheduledAt,omitempty" jsonschema:"AAAA-MM-DDTHH:MM no horário local; omita para deixar sem data"`
	postFields
}

type updatePostInput struct {
	PostID int64 `json:"postId"`
	postFields
}

type rescheduleInput struct {
	PostID      int64  `json:"postId"`
	ScheduledAt string `json:"scheduledAt" jsonschema:"nova data AAAA-MM-DDTHH:MM; string vazia remove a data"`
}

type postponeInput struct {
	PostID  int64  `json:"postId"`
	Mode    string `json:"mode" jsonschema:"days (soma dias), date (move para date) ou next_free (próximo dia livre do perfil)"`
	Days    int    `json:"days,omitempty" jsonschema:"quantos dias, no modo days"`
	Date    string `json:"date,omitempty" jsonschema:"AAAA-MM-DDTHH:MM, no modo date"`
	Reason  string `json:"reason,omitempty" jsonschema:"motivo, guardado no histórico"`
	Cascade bool   `json:"cascade,omitempty" jsonschema:"empurra junto os próximos posts não publicados do perfil"`
}

type platformStatusInput struct {
	PostID   int64   `json:"postId"`
	Platform string  `json:"platform"`
	Status   string  `json:"status" jsonschema:"pending, published ou skipped"`
	URL      *string `json:"url,omitempty" jsonschema:"link da publicação; omita para manter o link salvo"`
}

type deletePostOutput struct {
	DeletedID int64  `json:"deletedId"`
	Title     string `json:"title"`
}

type statsInput struct {
	ProfileID *int64 `json:"profileId,omitempty" jsonschema:"omita para somar todos os perfis"`
}

func (s *server) addPostTools(m *mcp.Server) {
	mcp.AddTool(m, &mcp.Tool{
		Name:        "list_posts",
		Description: "Lista posts em resumo (sem roteiro e descrição), com filtros. Agendados primeiro, em ordem de data; depois os sem data.",
		Annotations: readOnly("Listar posts"),
	}, s.listPosts)

	mcp.AddTool(m, &mcp.Tool{
		Name:        "get_post",
		Description: "Retorna um post completo, com roteiro, metadados e o histórico de adiamentos.",
		Annotations: readOnly("Ver post"),
	}, s.getPost)

	mcp.AddTool(m, &mcp.Tool{
		Name:        "get_stats",
		Description: "Contagem de posts por etapa, atrasados, desta semana, sem data e adiados.",
		Annotations: readOnly("Ver estatísticas"),
	}, s.getStats)

	mcp.AddTool(m, &mcp.Tool{
		Name:        "create_post",
		Description: "Cria um post. Sem platforms, usa todas as do perfil; sem format e status, cria um vídeo curto na etapa Ideia.",
		Annotations: writes("Criar post", false),
	}, s.createPost)

	mcp.AddTool(m, &mcp.Tool{
		Name:        "update_post",
		Description: "Edita somente os campos informados de um post; os demais são mantidos. Cada campo informado substitui o valor atual. Não muda a data.",
		Annotations: writes("Editar post", true),
	}, s.updatePost)

	mcp.AddTool(m, &mcp.Tool{
		Name:        "reschedule_post",
		Description: "Define, troca ou remove a data de um post. Mover para mais tarde é registrado como adiamento.",
		Annotations: writes("Reagendar post", true),
	}, s.reschedulePost)

	mcp.AddTool(m, &mcp.Tool{
		Name:        "postpone_post",
		Description: "Adia um post não publicado, com registro no histórico e opção de empurrar a fila do perfil dono (cascade). next_free procura um dia livre para o dono e os colaboradores.",
		Annotations: writes("Adiar post", true),
	}, s.postponePost)

	mcp.AddTool(m, &mcp.Tool{
		Name:        "set_platform_status",
		Description: "Registra a situação de um post em uma plataforma (não publica nada na rede). Com todas publicadas, o post vira Publicado.",
		Annotations: writes("Marcar publicação", true),
	}, s.setPlatformStatus)

	mcp.AddTool(m, &mcp.Tool{
		Name:        "delete_post",
		Description: "Exclui um post com o roteiro, os metadados e o histórico. Não dá para desfazer.",
		Annotations: writes("Excluir post", true),
	}, s.deletePost)
}

func (s *server) listPosts(_ context.Context, _ *mcp.CallToolRequest, in listPostsInput) (*mcp.CallToolResult, listPostsOutput, error) {
	out := listPostsOutput{Posts: []postSummary{}}
	posts, err := s.posts.ListPosts(models.PostFilter{
		ProfileID: in.ProfileID, ThemeID: in.ThemeID, Status: in.Status, Platform: in.Platform,
		From: in.From, To: in.To, Search: in.Search, Unscheduled: in.Unscheduled,
	})
	if err != nil {
		return nil, out, err
	}
	out.Total = len(posts)
	limit := in.Limit
	if limit <= 0 {
		limit = defaultListLimit
	}
	limit = min(limit, maxListLimit)
	start := min(max(in.Offset, 0), len(posts))
	for _, p := range posts[start:min(start+limit, len(posts))] {
		out.Posts = append(out.Posts, postSummary{
			ID: p.ID, ProfileID: p.ProfileID, CollaboratorIDs: p.CollaboratorIDs, ThemeID: p.ThemeID, Title: p.Title, Format: p.Format,
			Status: p.Status, ScheduledAt: p.ScheduledAt, PublishedAt: p.PublishedAt,
			PostponeCount: p.PostponeCount, HasScript: p.Script != "", Platforms: p.Platforms,
		})
	}
	return nil, out, nil
}

func (s *server) getPost(_ context.Context, _ *mcp.CallToolRequest, in postIDInput) (*mcp.CallToolResult, getPostOutput, error) {
	out := getPostOutput{Postponements: []models.Postponement{}}
	post, err := s.posts.GetPost(in.PostID)
	if err != nil {
		return nil, out, err
	}
	history, err := s.posts.ListPostponements(in.PostID)
	if err != nil {
		return nil, out, err
	}
	return nil, getPostOutput{Post: post, Postponements: history}, nil
}

func (s *server) getStats(_ context.Context, _ *mcp.CallToolRequest, in statsInput) (*mcp.CallToolResult, models.Stats, error) {
	stats, err := s.posts.GetStats(in.ProfileID)
	return nil, stats, err
}

func apply(p *models.Post, f postFields) {
	set(&p.Title, f.Title)
	set(&p.Description, f.Description)
	set(&p.Script, f.Script)
	set(&p.Notes, f.Notes)
	set(&p.Tags, f.Tags)
	set(&p.Hashtags, f.Hashtags)
	set(&p.Format, f.Format)
	set(&p.Status, f.Status)
	set(&p.CollaboratorIDs, f.CollaboratorIDs)
	if f.ThemeID != nil {
		p.ThemeID = f.ThemeID
		if *f.ThemeID == 0 {
			p.ThemeID = nil
		}
	}
	if f.Platforms != nil {
		p.Platforms = []models.PostPlatform{}
		for _, id := range *f.Platforms {
			p.Platforms = append(p.Platforms, models.PostPlatform{Platform: id})
		}
	}
}

func (s *server) createPost(_ context.Context, _ *mcp.CallToolRequest, in createPostInput) (*mcp.CallToolResult, models.Post, error) {
	p := models.Post{ProfileID: in.ProfileID, ScheduledAt: &in.ScheduledAt, Platforms: []models.PostPlatform{}}
	if in.Platforms == nil {
		profile, err := s.profiles.GetProfile(in.ProfileID)
		if err != nil {
			return nil, p, err
		}
		for _, pp := range profile.Platforms {
			p.Platforms = append(p.Platforms, models.PostPlatform{Platform: pp.Platform})
		}
	}
	apply(&p, in.postFields)
	saved, err := s.posts.SavePost(p)
	return nil, saved, err
}

func (s *server) updatePost(_ context.Context, _ *mcp.CallToolRequest, in updatePostInput) (*mcp.CallToolResult, models.Post, error) {
	p, err := s.posts.GetPost(in.PostID)
	if err != nil {
		return nil, p, err
	}
	apply(&p, in.postFields)
	saved, err := s.posts.SavePost(p)
	return nil, saved, err
}

func (s *server) reschedulePost(_ context.Context, _ *mcp.CallToolRequest, in rescheduleInput) (*mcp.CallToolResult, models.Post, error) {
	post, err := s.posts.Reschedule(in.PostID, &in.ScheduledAt)
	return nil, post, err
}

func (s *server) postponePost(_ context.Context, _ *mcp.CallToolRequest, in postponeInput) (*mcp.CallToolResult, models.PostponeResult, error) {
	result, err := s.posts.Postpone(models.PostponeRequest{
		PostID: in.PostID, Mode: in.Mode, Days: in.Days, Date: in.Date, Reason: in.Reason, Cascade: in.Cascade,
	})
	return nil, result, err
}

func (s *server) setPlatformStatus(_ context.Context, _ *mcp.CallToolRequest, in platformStatusInput) (*mcp.CallToolResult, models.Post, error) {
	post, err := s.posts.GetPost(in.PostID)
	if err != nil {
		return nil, post, err
	}
	// The service overwrites the link, so an omitted url has to be carried over.
	var url string
	for _, pp := range post.Platforms {
		if pp.Platform == in.Platform {
			url = pp.URL
		}
	}
	set(&url, in.URL)
	updated, err := s.posts.SetPlatformStatus(in.PostID, in.Platform, in.Status, url)
	return nil, updated, err
}

func (s *server) deletePost(_ context.Context, _ *mcp.CallToolRequest, in postIDInput) (*mcp.CallToolResult, deletePostOutput, error) {
	var out deletePostOutput
	post, err := s.posts.GetPost(in.PostID)
	if err != nil {
		return nil, out, err
	}
	if err := s.posts.DeletePost(in.PostID); err != nil {
		return nil, out, err
	}
	return nil, deletePostOutput{DeletedID: post.ID, Title: post.Title}, nil
}
