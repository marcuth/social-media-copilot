<script setup lang="ts">
import { Copy, ExternalLink } from "@lucide/vue"
import { Browser } from "@wailsio/runtime"
import { computed, ref } from "vue"

import { Button } from "@/components/ui/button"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { toast } from "@/lib/toast"

const SERVER_NAME = "social-media-copilot"
const RELEASES_URL = "https://github.com/marcuth/social-media-copilot/releases"

const EXAMPLE_PATH = navigator.userAgent.includes("Windows")
    ? "C:\\caminho\\para\\social-media-copilot-mcp.exe"
    : "/caminho/para/social-media-copilot-mcp"

const path = ref("")
// "Copiar como caminho" do Windows traz aspas junto
const serverPath = computed(
    () => path.value.trim().replace(/^"(.*)"$/, "$1") || EXAMPLE_PATH,
)

const snippets = computed(() => [
    {
        title: "Claude Code (no terminal)",
        text: `claude mcp add --scope user ${SERVER_NAME} -- "${serverPath.value}"`,
    },
    {
        title: "Claude Desktop, Cursor e outros (arquivo JSON)",
        text: JSON.stringify(
            {
                mcpServers: {
                    [SERVER_NAME]: { command: serverPath.value },
                },
            },
            null,
            4,
        ),
    },
])

async function copy(text: string): Promise<void> {
    try {
        await navigator.clipboard.writeText(text)
        toast("Copiado.")
    } catch {
        toast("Não foi possível copiar. Selecione o texto e copie.", "error")
    }
}
</script>

<template>
    <div class="space-y-6">
        <div>
            <h2 class="font-heading text-lg font-bold">Agentes de IA (MCP)</h2>
            <p class="text-sm text-muted-foreground">
                Conecte o Claude Code, o Claude Desktop, o Cursor ou outro
                cliente MCP para que o assistente consulte sua agenda, crie
                ideias, salve roteiros e legendas, reagende e marque o que já
                foi publicado. Com o app aberto, as mudanças aparecem em
                instantes.
            </p>
        </div>

        <div
            class="space-y-2 rounded-xl border border-border/60 bg-card p-6 text-sm text-muted-foreground shadow-xs"
        >
            <h3 class="font-semibold text-foreground">Antes de conectar</h3>
            <p>
                O que o assistente ler (perfis, posts e roteiros) é enviado ao
                modelo que ele usa. Chaves de API, conversas do chat e backups
                não são acessíveis. Ele pode excluir posts; perfis e temas só
                podem ser excluídos aqui no app.
            </p>
            <p>
                No editor de posts, suas alterações não salvas são mantidas e
                você é avisado se o post mudar por fora. Um perfil que já está
                aberto para edição não se atualiza: salvá-lo pode desfazer a
                mudança do assistente.
            </p>
        </div>

        <div
            class="space-y-4 rounded-xl border border-border/60 bg-card p-6 shadow-xs"
        >
            <div>
                <h3 class="font-semibold">1. Baixe o servidor</h3>
                <p class="mt-1 text-sm text-muted-foreground">
                    Ele é um programa separado do app: o arquivo
                    social-media-copilot-mcp do seu sistema, na página de
                    Releases. No Linux, dê permissão de execução com chmod +x.
                    Ao atualizar o app, baixe também a versão nova do servidor.
                </p>
            </div>
            <Button variant="outline" @click="Browser.OpenURL(RELEASES_URL)"
                ><ExternalLink /> Abrir página de Releases</Button
            >
        </div>

        <div
            class="space-y-4 rounded-xl border border-border/60 bg-card p-6 shadow-xs"
        >
            <div>
                <h3 class="font-semibold">2. Registre no seu cliente</h3>
                <p class="mt-1 text-sm text-muted-foreground">
                    Informe onde você salvou o arquivo e copie a opção do seu
                    cliente.
                </p>
            </div>
            <div class="space-y-2">
                <Label for="mcp-path">Caminho completo do arquivo</Label>
                <Input
                    id="mcp-path"
                    v-model="path"
                    :placeholder="EXAMPLE_PATH"
                    spellcheck="false"
                />
            </div>
            <div v-for="s in snippets" :key="s.title" class="space-y-2">
                <div class="flex items-center justify-between gap-2">
                    <p class="text-sm font-medium">{{ s.title }}</p>
                    <Button
                        variant="ghost"
                        size="sm"
                        :aria-label="`Copiar: ${s.title}`"
                        @click="copy(s.text)"
                        ><Copy /> Copiar</Button
                    >
                </div>
                <pre
                    class="overflow-x-auto rounded-lg bg-muted p-3 font-mono text-xs leading-relaxed select-text"
                ><code>{{ s.text }}</code></pre>
            </div>
        </div>
    </div>
</template>
