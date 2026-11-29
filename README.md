<div align="center">

<img src="./frontend/public/icon.png" alt="Social Media Copilot" height="96" />

# Social Media Copilot

**Planeje seus posts em vários perfis e deixe a IA ajudar com roteiros, legendas e ideias, tudo no seu computador.**

[Baixar](https://github.com/marcuth/social-media-copilot/releases) · [Primeiros passos](#-primeiros-passos) · [Funcionalidades](#-o-que-você-pode-fazer) · [Perguntas frequentes](#-perguntas-frequentes)

</div>

![Calendário de publicações](./docs/screenshots/calendar.png)

---

## 💡 O que é

O **Social Media Copilot** é um aplicativo de desktop para quem cria conteúdo para redes sociais, sozinho ou com uma equipe pequena. Ele junta duas coisas:

1. **Um calendário de publicações** para todos os seus perfis, com quadro de produção, adiamentos e histórico.
2. **Um copiloto de IA** que conhece seus perfis, a sua agenda e o post que você está editando, e ajuda a escrever roteiros, títulos, descrições, hashtags e ideias.

Você escolhe qual IA usar. Seus dados ficam no seu computador, e só o que você pede para a IA vai ao provedor escolhido.

## ✨ O que você pode fazer

### 📅 Ver tudo em um calendário

Veja o mês inteiro, arraste um post para outro dia para reagendar e acompanhe o que está **atrasado**, o que vai sair **nesta semana** e o que ainda está **sem data**.

![Calendário de publicações](./docs/screenshots/calendar.png)

### 🧩 Acompanhar a produção

O quadro de produção mostra cada post na sua etapa: **Ideia, Roteiro, Gravação, Edição, Pronto** e **Publicado**. Arraste os cartões conforme o trabalho avança e filtre por tema ou plataforma.

![Quadro de produção](./docs/screenshots/pipeline.png)

### 👥 Gerenciar vários perfis

Cada perfil é um canal ou uma marca, com as plataformas em que publica (YouTube, TikTok, Instagram, Facebook, X, Threads, LinkedIn, Pinterest e Kwai), o @ em cada uma, nicho, público e tom de voz. A IA usa essas informações para escrever como o seu perfil. Organize o conteúdo em **temas** para filtrar e dar contexto.

![Perfis e temas](./docs/screenshots/profiles.png)

### 🤝 Fazer posts cruzados

No editor, adicione outros perfis como **colaboradores** de um post. Ele continua tendo um perfil principal, que define o tema e as plataformas, e passa a aparecer no calendário, no quadro de produção e nos números de todos os participantes, marcado nos cartões. Ao adiar para o **próximo dia livre**, o app procura um dia livre para todos. Já **empurrar a fila** move só os posts do perfil principal. A IA considera o público dos colaboradores ao escrever, e o servidor MCP também lê e altera essa lista.

### ✍️ Escrever com ajuda da IA

No editor de cada post você preenche título, descrição, tags, hashtags e roteiro. O Copiloto:

- **Escreve o roteiro** em tempo real, com a duração e as instruções que você pedir.
- **Sugere os metadados** (título, descrição, tags e hashtags) respeitando as regras de cada plataforma.
- **Propõe ideias novas** na tela _Ideias com IA_, que entram direto na produção.
- Segue **métodos de escrita** (as _skills_) escolhidos conforme o formato e a plataforma, e você pode desligá-las quando quiser.

![Editor de posts com o Copiloto](./docs/screenshots/post-editor.png)

### ⏳ Adiar sem bagunçar a agenda

Escolha **+1 dia**, **+3 dias**, **+1 semana**, o **próximo dia livre** do perfil ou uma data específica. Com **empurrar a fila**, os próximos posts do perfil andam junto, mantendo o espaçamento. Todo adiamento fica registrado no histórico do post.

![Adiar um post](./docs/screenshots/postpone.png)

### 🤖 Conversar com o Copilot

Abra o chat em qualquer tela e pergunte o que quiser: "Como está minha agenda?", "Me dê 3 ideias para a semana", "Reescreva essa legenda". O Copiloto vê seus perfis, a agenda e o post aberto, então responde sem você precisar explicar o contexto. O painel pode ser expandido para tela cheia, e as conversas ficam salvas.

![Chat com o Copilot](./docs/screenshots/copilot-chat.png)

![Chat expandido](./docs/screenshots/copilot-expanded.png)

### 🌐 Pesquisar na web

O Copiloto pesquisa fatos atuais e lê links no chat, e pode pesquisar antes de escrever roteiros e ideias. Usa a busca do próprio provedor quando ela existe (Anthropic, Google e OpenAI) e o [Firecrawl](https://www.firecrawl.dev) nos demais, inclusive com modelos locais.

![Pesquisa na web](./docs/screenshots/settings-web.png)

### 🔌 Use a IA que você preferir

Funciona com **OpenAI, Anthropic, Google Gemini, DeepSeek, Groq, OpenRouter, LM Studio, Ollama** ou qualquer API compatível com a da OpenAI. Cadastre vários provedores e troque quando quiser. Com um modelo local, nada sai do seu computador.

![Provedores de IA](./docs/screenshots/settings-providers.png)

### 🔗 Conectar agentes de IA (MCP)

O **servidor MCP** permite que assistentes como Claude Code, Claude Desktop e Cursor trabalhem no seu calendário: consultar perfis e posts, criar ideias, escrever e salvar roteiros e legendas, reagendar, adiar e marcar o que já foi publicado. Com o app aberto, as mudanças aparecem na hora.

O passo a passo, com os comandos prontos para copiar, também está no app em **Configurações > MCP**.

1. Baixe o `social-media-copilot-mcp-...` na página de [Releases](https://github.com/marcuth/social-media-copilot/releases) (ou compile com `go build ./cmd/social-media-copilot-mcp`). No Linux, dê permissão de execução com `chmod +x`.
2. Abra o app ao menos uma vez, para o banco de dados ser criado.
3. Registre o servidor no seu cliente. No Claude Code:

```bash
claude mcp add --scope user social-media-copilot -- /caminho/para/social-media-copilot-mcp
```

Em clientes configurados por JSON (Claude Desktop, Cursor):

```json
{
    "mcpServers": {
        "social-media-copilot": {
            "command": "C:\caminho\para\social-media-copilot-mcp.exe"
        }
    }
}
```

| Para               | Ferramentas                                                                                                             |
| ------------------ | ----------------------------------------------------------------------------------------------------------------------- |
| Consultar          | `get_catalog`, `list_profiles`, `list_posts`, `get_post`, `get_stats`, `list_skills`, `get_skill`                        |
| Criar e editar     | `save_profile`, `save_theme`, `create_post`, `update_post`                                                              |
| Agenda e publicação | `reschedule_post`, `postpone_post`, `set_platform_status`                                                              |
| Excluir            | `delete_post` (perfis e temas só podem ser excluídos no app)                                                            |

Suas chaves de API, as conversas do chat e os backups **não** são acessíveis pelo MCP. O que o assistente lê (perfis, posts, roteiros) vai para o modelo que ele usa. Se o seu banco fica em outro lugar, defina a variável `SMC_DB_PATH` na configuração do servidor. Depois de atualizar o app, atualize também o servidor MCP.

### 📚 Skills: métodos que a IA segue

As skills são guias de método que o Copiloto aplica sozinho: roteiros de YouTube longo, Shorts (método GPC: Gancho, Progresso, Clímax), legendas, carrosséis, hashtags e planos de conteúdo para o Instagram. Você pode ler e ligar ou desligar cada uma.

![Skills](./docs/screenshots/settings-skills.png)

### 🔒 Seus dados, no seu computador

Tudo fica num banco de dados local. Não existe conta, login nem servidor do Social Media Copilot. Você pode **exportar um backup** e **restaurá-lo** depois, inclusive em outro computador.

![Backup e restauração](./docs/screenshots/settings-backup.png)

### 🎨 Tema claro e escuro

Escolha entre claro, escuro ou o mesmo do seu sistema.

![Tema claro](./docs/screenshots/calendar-light.png)

---

## 🚀 Primeiros passos

### 1. Instalar

Baixe o arquivo mais recente na página de [**Releases**](https://github.com/marcuth/social-media-copilot/releases):

| Sistema     | Arquivo                                                  |
| ----------- | -------------------------------------------------------- |
| **Windows** | `...-windows-amd64-setup.exe` (instalador) ou o `.exe` portátil |
| **Linux**   | `.AppImage` (portátil) ou `.deb`                         |

> Prefere compilar você mesmo? Veja [Para desenvolvedores](#-para-desenvolvedores).

### 2. Configurar a IA

Abra **Configurações > Provedores de IA**, escolha um modelo pronto (ou crie um personalizado) e informe:

| Campo            | O que colocar                                                                                        |
| ---------------- | ---------------------------------------------------------------------------------------------------- |
| **Chave de API** | A chave gerada no site do provedor (modelos locais, como o Ollama, normalmente não exigem)           |
| **Modelo**       | O nome do modelo que você quer usar (ex.: `gpt-4o-mini`, `llama3.2`)                                 |
| **URL base**     | Só para provedores compatíveis com OpenAI ou locais (ex.: `http://localhost:11434` para o Ollama)    |

### 3. Criar seu primeiro perfil

Em **Perfis e temas**, crie um perfil, marque as plataformas em que ele publica e descreva nicho, público e tom de voz. Depois clique em **Novo post** e peça um roteiro ao Copiloto.

### Dica de fluxo

1. Capture as ideias em **Ideias com IA** ou direto como posts na etapa _Ideia_.
2. Gere o roteiro e os metadados no editor e ajuste do seu jeito.
3. Marque a data e acompanhe pelo calendário e pelo quadro de produção.
4. Ao publicar, marque cada plataforma como publicada e guarde o link.

---

## ❓ Perguntas frequentes

**O app publica os posts por mim?**
Não. Ele organiza e ajuda a produzir o conteúdo. Você publica em cada rede e marca no app o que já saiu, com o link.

**Meus dados são enviados para algum lugar?**
Seus perfis, posts e agenda ficam só no seu computador. Se você conectar um assistente pelo MCP, o que ele ler vai para o modelo dele. Quando você usa o Copiloto, o contexto necessário e a sua mensagem vão ao provedor de IA que você configurou, e a política de privacidade dele passa a valer. Para que nada saia do computador, use um modelo local (Ollama, LM Studio). Se ligar a pesquisa na web, as buscas e os links lidos passam pelo provedor ou pelo Firecrawl.

**Preciso pagar alguma coisa?**
O app é gratuito e open source. Provedores de IA na nuvem podem cobrar pelo uso da API, e modelos locais são gratuitos.

**Onde ficam guardadas as minhas chaves de API?**
No banco de dados local, em texto simples, no seu computador. O backup também inclui as chaves, então guarde o arquivo com cuidado e evite usar o app em computadores compartilhados.

**O app funciona sem internet?**
Sim, com um modelo local. O calendário, o quadro e o editor não dependem de internet.

**Como levo meus dados para outro computador?**
Em **Configurações > Backup**, exporte um arquivo e restaure-o no outro computador. Antes de restaurar, o app guarda uma cópia do estado atual. Atenção: restaurar substitui os dados atuais.

**Onde fica o banco de dados?**
Em `%APPDATA%\social-media-copilot` no Windows e em `~/.config/social-media-copilot` no Linux.

**A IA escreveu algo errado.**
Ela é uma ajudante, não uma fonte de verdade. Revise fatos, números e promessas antes de publicar.

---

## 🧑‍💻 Para desenvolvedores

Stack: [Wails v3](https://v3.wails.io) (Go) + Vue 3 + TypeScript + Vite + Tailwind CSS 4 + shadcn-vue, com SQLite local (sem CGO) e [GoAI](https://github.com/zendev-sh/goai) para falar com os provedores.

**Pré-requisitos:** Go 1.26+, Node 20+ e o CLI do Wails.

```bash
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0

wails3 dev      # app com hot reload
wails3 build    # gera bin/social-media-copilot(.exe)
wails3 package  # instalador (Windows: NSIS; Linux: AppImage, deb, rpm)
go test ./...   # testes do backend
go build -o bin/ ./cmd/social-media-copilot-mcp   # servidor MCP
```

Para usar outro banco (por exemplo, para testes), defina `SMC_DB_PATH`. As releases são geradas pelo workflow `.github/workflows/release.yml` quando uma release é publicada.

Detalhes de arquitetura e convenções em [`CLAUDE.md`](./CLAUDE.md).

## 📄 Licença

[MIT](./LICENSE) © [Marcuth](https://marcuth.dev)

As skills de Instagram vêm de [sergebulaev/instagram-skills](https://github.com/sergebulaev/instagram-skills) (MIT, © Sergey Bulaev).

---

<div align="center">

Feito com ❤️ por Marcuth.

</div>
