package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/marcuth/social-media-copilot/internal/models"
	"github.com/marcuth/social-media-copilot/internal/services"
)

type noInput struct{}

type profileWithThemes struct {
	models.Profile
	Themes []models.Theme `json:"themes"`
}

type listProfilesOutput struct {
	Profiles []profileWithThemes `json:"profiles"`
}

type saveProfileInput struct {
	ID          int64                     `json:"id,omitempty" jsonschema:"id do perfil a editar; omita para criar um perfil"`
	Name        *string                   `json:"name,omitempty" jsonschema:"nome do perfil (obrigatório ao criar)"`
	Description *string                   `json:"description,omitempty"`
	Niche       *string                   `json:"niche,omitempty"`
	Audience    *string                   `json:"audience,omitempty" jsonschema:"público-alvo"`
	Tone        *string                   `json:"tone,omitempty" jsonschema:"tom de voz"`
	Language    *string                   `json:"language,omitempty" jsonschema:"idioma do conteúdo, ex.: pt-BR"`
	Color       *string                   `json:"color,omitempty" jsonschema:"cor em hexadecimal, ex.: #3F51D9"`
	Platforms   *[]models.ProfilePlatform `json:"platforms,omitempty" jsonschema:"substitui a lista inteira de plataformas; omita para manter"`
}

type saveThemeInput struct {
	ID          int64   `json:"id,omitempty" jsonschema:"id do tema a editar; omita para criar um tema"`
	ProfileID   int64   `json:"profileId,omitempty" jsonschema:"perfil dono do tema (obrigatório ao criar; não muda depois)"`
	Name        *string `json:"name,omitempty" jsonschema:"nome do tema (obrigatório ao criar)"`
	Description *string `json:"description,omitempty"`
	Color       *string `json:"color,omitempty" jsonschema:"cor em hexadecimal"`
}

func (s *server) addProfileTools(m *mcp.Server) {
	mcp.AddTool(m, &mcp.Tool{
		Name:        "get_catalog",
		Description: "Lista as plataformas (com orientações de escrita), os formatos e as etapas de produção aceitos.",
		Annotations: readOnly("Ver catálogo"),
	}, func(context.Context, *mcp.CallToolRequest, noInput) (*mcp.CallToolResult, services.Catalog, error) {
		return nil, services.CatalogService{}.GetCatalog(), nil
	})

	mcp.AddTool(m, &mcp.Tool{
		Name:        "list_profiles",
		Description: "Lista os perfis do criador com nicho, público, tom de voz, plataformas e temas.",
		Annotations: readOnly("Listar perfis"),
	}, s.listProfiles)

	mcp.AddTool(m, &mcp.Tool{
		Name:        "save_profile",
		Description: "Cria um perfil ou edita os campos informados de um perfil existente.",
		Annotations: writes("Salvar perfil", true),
	}, s.saveProfile)

	mcp.AddTool(m, &mcp.Tool{
		Name:        "save_theme",
		Description: "Cria um tema (assunto recorrente) de um perfil ou edita um tema existente.",
		Annotations: writes("Salvar tema", true),
	}, s.saveTheme)
}

func (s *server) listProfiles(context.Context, *mcp.CallToolRequest, noInput) (*mcp.CallToolResult, listProfilesOutput, error) {
	out := listProfilesOutput{Profiles: []profileWithThemes{}}
	profiles, err := s.profiles.ListProfiles()
	if err != nil {
		return nil, out, err
	}
	themes, err := s.profiles.ListThemes(0)
	if err != nil {
		return nil, out, err
	}
	for _, p := range profiles {
		item := profileWithThemes{Profile: p, Themes: []models.Theme{}}
		for _, t := range themes {
			if t.ProfileID == p.ID {
				item.Themes = append(item.Themes, t)
			}
		}
		out.Profiles = append(out.Profiles, item)
	}
	return nil, out, nil
}

func (s *server) saveProfile(_ context.Context, _ *mcp.CallToolRequest, in saveProfileInput) (*mcp.CallToolResult, models.Profile, error) {
	p := models.Profile{Platforms: []models.ProfilePlatform{}}
	if in.ID != 0 {
		current, err := s.profiles.GetProfile(in.ID)
		if err != nil {
			return nil, p, err
		}
		p = current
	}
	set(&p.Name, in.Name)
	set(&p.Description, in.Description)
	set(&p.Niche, in.Niche)
	set(&p.Audience, in.Audience)
	set(&p.Tone, in.Tone)
	set(&p.Language, in.Language)
	set(&p.Color, in.Color)
	set(&p.Platforms, in.Platforms)
	saved, err := s.profiles.SaveProfile(p)
	return nil, saved, err
}

func (s *server) findTheme(id int64) (models.Theme, error) {
	themes, err := s.profiles.ListThemes(0)
	if err != nil {
		return models.Theme{}, err
	}
	for _, t := range themes {
		if t.ID == id {
			return t, nil
		}
	}
	return models.Theme{}, services.ErrNotFound
}

func (s *server) saveTheme(_ context.Context, _ *mcp.CallToolRequest, in saveThemeInput) (*mcp.CallToolResult, models.Theme, error) {
	t := models.Theme{ProfileID: in.ProfileID}
	if in.ID != 0 {
		current, err := s.findTheme(in.ID)
		if err != nil {
			return nil, t, err
		}
		t = current
	} else if _, err := s.profiles.GetProfile(in.ProfileID); err != nil {
		return nil, t, err
	}
	set(&t.Name, in.Name)
	set(&t.Description, in.Description)
	set(&t.Color, in.Color)
	saved, err := s.profiles.SaveTheme(t)
	return nil, saved, err
}
