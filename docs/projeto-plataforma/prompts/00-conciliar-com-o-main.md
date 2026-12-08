# 00 · Conciliar com o main

Antes, no PowerShell (a árvore `D:\Projeto-Escolar-Alcance` está no branch antigo `feat/m9b-recuperacao`, com conflito de stash). Os documentos novos estão fora do Git e sobrevivem à troca de branch:

```powershell
cd D:\Projeto-Escolar-Alcance
git reset -q
git checkout HEAD -- CLAUDE.md docs/design/README.md web/src/paginas/painel-performance/PaginaPerformance.tsx
git checkout HEAD -- docs/README.md docs/arquitetura/adr/README.md docs/produto/decisoes-pendentes.md
Remove-Item .claude/agents/frontend-developer.md
git fetch origin
git checkout main
git pull
git worktree prune
git status
```

Depois, no Claude Code:

```text
Leia o CLAUDE.md, docs/produto/estagio-esforco-e-roadmap-plataforma.md (seções 6 e 7), docs/produto/benchmark-clipescola.md e docs/projeto-plataforma/README.md.

1. Confira os números: a última ADR e a última D- do main. Se já existirem ADR-0026, D-165 a D-174, marcos M14 a M22 ou MC10 a MC14, renumere nos documentos novos (projeto-comunicacao, projeto-plataforma, benchmark, estágio, entrevistas) antes de seguir e me avise.
2. Acrescente a docs/produto/decisoes-pendentes.md as linhas e as seções D-165 a D-174, sem alterar as existentes.
3. Acrescente ao docs/README.md: docs/projeto-comunicacao/ (D-165, ADR-0026), docs/projeto-plataforma/ (prefixos RFP-, RNP-, RNFP-, CTP-, PU-, HP-, LP-, BC-), o benchmark, o estágio e as entrevistas de 2026-11-22 e 2026-11-24.
4. Acrescente a ADR-0026 a docs/arquitetura/adr/README.md.
5. No docs/produto/roadmap.md, acrescente a seção "Plataforma única (D-166)", com as ondas do estágio e os marcos de docs/projeto-plataforma/04-projeto/plano-de-projeto.md, marcada como proposta até as respostas da D-167 a D-173.
6. No Comunica, marque RFC-ACE-10 e as pendências da ADR-0010 como cumpridas pelo M12, e aponte a D-174 (reaproveitar o correio do M13) no plano do MC0.
7. Rode a conferência de links de docs/ e corrija os quebrados.

Use a skill documentar. Um commit só de documentação, em Conventional Commits, num branch docs/plataforma-unica, e abra o PR para o main.
```
