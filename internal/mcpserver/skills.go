package mcpserver

import (
	"context"
	"errors"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/marcuth/social-media-copilot/internal/services"
)

type listSkillsOutput struct {
	Skills []services.SkillInfo `json:"skills"`
}

type skillInput struct {
	ID string `json:"id" jsonschema:"id da skill, vindo de list_skills"`
}

type skillOutput struct {
	ID   string `json:"id"`
	Text string `json:"text"`
}

func (s *server) addSkillTools(m *mcp.Server) {
	mcp.AddTool(m, &mcp.Tool{
		Name:        "list_skills",
		Description: "Lista os manuais de método de escrita (skills) ligados no app e quando cada um se aplica.",
		Annotations: readOnly("Listar skills"),
	}, s.listSkills)

	mcp.AddTool(m, &mcp.Tool{
		Name:        "get_skill",
		Description: "Retorna o texto completo de uma skill ligada, para seguir o método ao escrever.",
		Annotations: readOnly("Ler skill"),
	}, s.getSkill)
}

// enabledSkills honours the switches in the app's settings.
func (s *server) enabledSkills() ([]services.SkillInfo, error) {
	all, err := s.skills.ListSkills()
	if err != nil {
		return nil, err
	}
	out := []services.SkillInfo{}
	for _, skill := range all {
		if skill.Enabled {
			out = append(out, skill)
		}
	}
	return out, nil
}

func (s *server) listSkills(context.Context, *mcp.CallToolRequest, noInput) (*mcp.CallToolResult, listSkillsOutput, error) {
	list, err := s.enabledSkills()
	if err != nil {
		return nil, listSkillsOutput{Skills: []services.SkillInfo{}}, err
	}
	return nil, listSkillsOutput{Skills: list}, nil
}

func (s *server) getSkill(_ context.Context, _ *mcp.CallToolRequest, in skillInput) (*mcp.CallToolResult, skillOutput, error) {
	var out skillOutput
	list, err := s.enabledSkills()
	if err != nil {
		return nil, out, err
	}
	for _, skill := range list {
		if skill.ID == in.ID {
			text, err := s.skills.GetSkillText(in.ID)
			return nil, skillOutput{ID: in.ID, Text: text}, err
		}
	}
	return nil, out, errors.New("skill desconhecida ou desligada no app")
}
