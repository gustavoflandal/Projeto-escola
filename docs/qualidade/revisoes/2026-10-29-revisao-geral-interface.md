# Revisão geral da interface (2026-10-29)

> Origem: pedido do responsável para revisar toda a interface (telas, fontes, alinhamentos) e proporcionar uma experiência amigável. Entrega no [PR #14](http://localhost:3000/Gustavo/Projeto-escola/pulls/14), commits `b850c3d` e `a4d4658`.

## Método

1. Criado o agente `engenheiro-interfaces` e as skills `corrigir-ui`, `tokens-e-tema` e `auditoria-a11y-ui` (`.claude/`), registrados no `CLAUDE.md`.
2. **Fase 1 (fundação):** tokens, `base.css`, `componentes.css` e `componentes/**`. Detalhe em [design/README.md](../../design/README.md#fundação-visual--revisão-de-2026-10-29).
3. **Fase 2 (telas), em paralelo, por grupo:** (a) entrar, senha, painel, painel de performance, amostra, turma e cabeçalho; (b) chamada, contraturno, calendário e grade horária; (c) avaliação, objetivos, conteúdo, boletim e quadro; (d) administração e alunos. Detalhe em [engenharia/frontend.md](../../engenharia/frontend.md).
4. Verificação: `typecheck`, `lint` e 283 testes Vitest passando; capturas regeradas em `docs/telas/` (m1, m2, m3, m3b, m5, ajuda).

## Achados e resolução

| Achado | Resolução |
| --- | --- |
| Carregando, vazio e erro como parágrafos soltos, sem mensagem da API nem ação | Componente `EstadoTela` (erro com `mensagem` do envelope e "Tentar de novo"; vazio com próximo passo) |
| Navegação e gaveta do cabeçalho renderizadas juntas (landmark "Principal" duplicado; 8 testes falhando) | `Cabecalho.tsx` renderiza uma só versão por `matchMedia`; teste novo para tela larga |
| Selo de atividades do contraturno "A Ativa / F Inativa" (letras de presença no lugar errado) | "Ativa" / "Inativa" |
| Cores e durações soltas (galeria, painel de ajuda, tooltip do mapa de calor com token inexistente) | Tokens de véu e de movimento; `ink-100` e `ink-invertido` |
| Campos com 15 px provocavam zoom no iPad | Campos em 16 px |
| Hierarquia de títulos pulando de `h1` para `h3` | `h2` em mapa de calor e cobertura; `.pagina-cabecalho` nas páginas |
| Painel de performance sem exibir erro de API; sombras decorativas; nota com ponto decimal | Erros por bloco; sombras removidas; vírgula decimal e "—" para nota nula |
| Severidade de alerta só por ponto colorido | Texto "Alta" ou "Média" (RN: cor nunca sozinha) |
| Dois erros `no-non-null-assertion` em `PaginaConteudo.tsx` | Removidos sem mudar comportamento |

## Pendências

Decisões e itens abertos estão em [decisoes-pendentes.md](../../produto/decisoes-pendentes.md) (D-33 a D-36). Além delas:

- **Capturas de m4 e painel não regeradas:** o catálogo `ferramentas/telas/telas.mjs` usa seletores que já não existem (`Ver anexos de…`, `#pp-turma`), desde antes desta revisão.
- **Conferência visual incompleta:** ninguém verificou todas as telas a 768, 1024 e 1280 px nos dois temas. Uma captura escura do quadro de médias parece mostrar as notas centralizadas, e não à direita; não investigado.
- **Turmas:** ativar e desativar continua por caixa no formulário, sem botão na linha.
- **Cálculo no cliente (performance):** a rosca de frequência e o percentual derivam de contagens da API; é só exibição, mas convém a API devolver o percentual pronto (regra 2 do `CLAUDE.md`).
