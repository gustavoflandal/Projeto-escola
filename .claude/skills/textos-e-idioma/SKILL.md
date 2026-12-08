---
name: textos-e-idioma
description: Como escrever qualquer texto visível ao usuário no Alcance com dois idiomas (pt-BR e espanhol, idioma da escola, ADR-0017) - dicionários do frontend e do servidor, nomes de chave, espaços para o vocabulário do perfil, plurais, datas e números por local, letras dos estados, erros da API e glossário. Use ao criar ou alterar tela, mensagem, erro, e-mail ou boletim, e ao extrair textos escritos direto no código.
---

# Textos e idioma

Fonte: [ADR-0017](../../../docs/arquitetura/adr/0017-perfil-regional-de-avaliacao.md), parte 2, e a D-40. **O idioma é da escola**, vale para todos os usuários e não há preferência por usuário. Os idiomas são `pt-BR` e `es`, este último com uma única tradução, neutra e formal ("usted"). O detalhe de arquivos e funções é definido no contrato do **M10**. Se ele divergir desta skill, o contrato vale e esta skill deve ser corrigida.

## Onde ficam

| O quê | Onde (previsto no M10) |
| --- | --- |
| Dicionário das telas | `web/src/idioma/pt-BR.ts` (referência) e `web/src/idioma/es.ts`, tipado contra o `pt-BR` |
| Uso nas telas | gancho `useTexto()` → `t('chamada.todosPresentes')`; formatos `formatarNumero`, `formatarData`, `formatarNota` |
| Dicionário do servidor | `internal/idioma/` (boletim, e-mails, nomes de mês e de dia) |
| Glossário escolar | `docs/produto/glossario-es.md` |

## Regras

1. **Nenhum texto solto em tela.** Todo rótulo, botão, título, mensagem, `aria-label`, `title`, `placeholder` e texto alternativo vem de `t(...)`. A regra de lint acusa texto literal em JSX.
2. **Toda chave existe nos dois idiomas.** Como o `es` é tipado contra o `pt-BR`, a chave que falta impede a compilação. Não contorne com `as any` nem com chave opcional.
3. **Nome da chave em português**, por tela e assunto, em `camelCase` com pontos: `objetivos.incluir`, `chamada.salvo`, `erros.MUITAS_REQUISICOES`, `comum.cancelar`. Reaproveite `comum.*` antes de criar uma chave nova.
4. **Frase com dado usa espaço nomeado, nunca concatenação.** Escreva `t('fechamento.titulo', { periodo })`, com `'Fechar o {periodo}'`, e não `'Fechar o ' + periodo`. A ordem das palavras muda entre os idiomas.
5. **O vocabulário do perfil não se traduz no dicionário.** O nome do período ("bimestre", "trimestre", "etapa") e o da série ("série", "grado", "curso") vêm do perfil da escola, já no idioma dela. O dicionário só tem o espaço.
6. **Plural** pelo auxiliar que usa `Intl.PluralRules`. Nada de `n === 1 ? 'aluno' : 'alunos'`.
7. **Datas, números, percentuais e notas** só pelos auxiliares de formato, com o local do perfil (`pt-BR`, `es-PY`, `es-AR`). Os três usam vírgula decimal. Um `toFixed` ou `toLocaleString()` sem local, aplicado direto em texto exibido, é defeito (exemplo: "79.8%" no alerta).
8. **Letras dos estados vêm do dicionário; o código não muda.**

   | Código no banco | pt-BR | es (a confirmar) |
   | --- | --- | --- |
   | `A` / `NA` / `NAV` | A / NA / NAV | L / NL / NE |
   | `P` / `F` / `FJ` | P / F / FJ | P / A / AJ |

   O `aria-label` também vem do dicionário, por extenso ("Logrado", "Ausencia justificada"). A regra 10 continua valendo: a letra sempre aparece.
9. **Erros da API:** a tela traduz pelo `codigo` do envelope (`erros.<CODIGO>`). Um código novo no servidor exige a tradução nos dois dicionários no mesmo commit. A `mensagem` do servidor serve só de reserva e para log.
10. **O texto dos usuários não se traduz:** objetivos, conteúdos, nomes, observações, justificativas.
11. **Espanhol:** neutro e formal ("usted", "ingrese", "guarde"), sem voseo nem regionalismo. Um termo escolar novo vai ao glossário com "a revisar por falante nativo".
12. **Comprimento:** o espanhol fica de 20% a 30% mais longo. Botões e cabeçalhos de grade não podem cortar texto em 768 px. Confira nas capturas em `es`.

## Testes
- Os testes de tela procuram o texto pelo dicionário `pt-BR` (`t('chamada.salvo')`), não por literal copiado.
- O teste do dicionário garante que nenhum valor em `es` está vazio ou igual à chave.
- Toda tela alterada gera captura também em `es` (`ferramentas/telas`, idioma do perfil da escola de demonstração).

## Checklist ao entregar
- [ ] `npm run lint` sem texto literal em JSX
- [ ] `npx tsc --noEmit` passa, sem chave faltando em `es`
- [ ] Nenhuma concatenação de frase; espaços nomeados para dado e vocabulário do perfil
- [ ] Números, datas e notas pelos auxiliares de formato
- [ ] Glossário atualizado se entrou termo escolar novo
- [ ] Capturas em `pt-BR` e em `es` das telas alteradas
