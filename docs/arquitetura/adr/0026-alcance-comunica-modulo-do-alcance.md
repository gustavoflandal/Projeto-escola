# 0026 · O Alcance Comunica é um módulo do Alcance, com a área da família isolada

- **Situação:** Aceita (desenho, aprovado pelo responsável em 2026-11-22); a revisão do `arquiteto` e do `seguranca-lgpd` precede o contrato do MC0
- **Data:** 2026-11-22
- **Origem:** [D-165](../../produto/decisoes-pendentes.md#d-165--módulo-de-comunicação-escola--família-); decisões [C-01 e C-02](../../projeto-comunicacao/04-projeto/decisoes-pendentes.md) do Comunica; [entrevista de 2026-11-22](../../produto/entrevistas/2026-11-22-modulo-comunicacao.md)

## Contexto

O responsável pediu um aplicativo de comunicação entre pais, professores e coordenação. A primeira proposta da equipe seguia o padrão do Lastro ([ADR-0007](0007-lastro-produto-separado.md)): produto separado, com banco e binário próprios, acoplado por API de leitura e eventos.

Em 2026-11-22 o responsável decidiu o contrário: "não é um produto novo, é apenas um título de referência para o apk". O nome escolhido, **Alcance Comunica**, identifica o aplicativo das famílias e o módulo, não outro produto.

A decisão traz três forças novas para o Alcance:

- até aqui, só funcionários da escola têm conta (`perfil_usuario`: professor, coordenação, administrador). Os responsáveis existem como cadastro (D-07), sem acesso;
- o Alcance pode rodar só na rede da escola (D-13). Um aplicativo para famílias exige endereço na internet;
- a sessão foi desenhada para tablets compartilhados ([ADR-0010](0010-autenticacao-e-sessao.md), item 5), não para o celular pessoal de um pai.

## Decisão

1. **O Alcance Comunica é um módulo do Alcance.** Mesmo repositório, mesmo binário, mesmo banco e mesma implantação. Não há venda isolada, cópia de cadastro nem integração por eventos. No código, o nome é `comunica`.
2. **O módulo é ligado por escola e vem desligado.** Desligado, suas rotas respondem 404, o menu não aparece e o Alcance se comporta como antes desta ADR.
3. **A família tem conta própria, fora de `usuario`.** O `responsavel` existente ganha uma conta de acesso em tabela própria. `perfil_usuario` não recebe valor novo.
4. **A família tem sessão própria**, com tabela e cookie separados dos da equipe. A duração segue a decisão C-08 do Comunica. A ADR-0010 continua valendo, sem mudança, para a equipe; as regras dela sobre senha, bloqueio, enumeração e limites valem também para a família.
5. **A família tem rotas próprias:** `/api/v1/familia/…`. A sessão da família é recusada em qualquer outra rota, e a da equipe, nessas. Um teste percorre o roteador e falha se uma rota não estiver classificada.
6. **As rotas da família só chamam serviços do Comunica.** Nenhuma chama cálculo, quadro, boletim, chamada, avaliação, anexos pedagógicos ou administração. A futura janela pedagógica (Fase 3 do Comunica) exigirá ADR própria e usará o cálculo único (regra inegociável 2), sobre o que a coordenação publicar.
7. **A autorização por vínculo ganha um segundo eixo.** O pacote `servico/autorizacao` ([ADR-0004](0004-autorizacao-por-vinculo.md)) passa a resolver responsável × aluno, com as mesmas regras: verificação no serviço, filtro no SQL, 404 fora do alcance.
8. **O cliente da família é compilado à parte** (`web/src/familia`), com os mesmos tokens e dicionários. O pacote que a família baixa não contém as telas da equipe.
9. **Auditoria e anexos são os do Alcance.** As ações do Comunica entram no catálogo do motor ([ADR-0018](0018-motor-de-auditoria.md)); publicação, resposta, remoção, supervisão, convite e fim de vínculo entram no mínimo obrigatório.
10. **Migrações só aditivas.** Nenhuma tabela pedagógica muda de significado.

## Alternativas consideradas

| Alternativa | Por que não |
| --- | --- |
| Produto separado, no padrão do Lastro | Descartada pelo responsável: o Comunica não é um produto. Evitaria expor o Alcance, ao custo de cadastro copiado, eventos e uma segunda implantação |
| Novo perfil `responsavel` em `usuario` | Toda verificação de perfil e todo teste de autorização existentes teriam de provar que não aceitam um pai. Um esquecimento vira vazamento de nota |
| Mesma sessão e mesmas rotas, com a diferença só no serviço | A separação dependeria de cada serviço lembrar de checar; com rotas e sessão separadas, o erro é barrado antes |
| Módulo sempre ligado | Obrigaria toda escola a expor o sistema à internet, contra a D-13 |

## Consequências

- **Positivas:** nenhum cadastro duplicado; a equipe usa o login que já tem; o Comunica herda auditoria, anexos, idiomas, tokens e a esteira de testes; a janela pedagógica futura não precisa de integração.
- **Negativas e custos:**
  - o banco que guarda notas passa a guardar contas de famílias, e o binário passa a ficar acessível pela internet quando o módulo está ligado. A superfície de ataque do Alcance cresce;
  - as pendências de produção da ADR-0010 (segundo fator, papel de banco restrito, imagens por digest) viram pré-requisito para ligar o módulo;
  - o módulo disputaria o tempo da Fase 1; por isso só começa depois dela (C-15 do Comunica, decidida em 2026-11-22);
  - um defeito do Comunica pode derrubar o registro pedagógico, por ser o mesmo processo.
- **Em aberto, para a revisão e para o contrato do MC0:**
  - como registrar o fim do vínculo em `aluno_responsavel`, que hoje não tem data de desativação;
  - como o motor de auditoria identifica um autor que não é `usuario`;
  - a configuração de proxy que publica só a área da família.
- **O que muda nos documentos:** `CLAUDE.md` (descrição, fontes, regras, estrutura), `docs/README.md`, `docs/arquitetura/visao-geral.md`, `modelo-de-dados.md`, `api.md`, `seguranca-e-lgpd.md` e o roadmap, à medida que os marcos MC0 em diante forem contratados. Nesta data, só `docs/README.md`, `decisoes-pendentes.md` e a pasta [docs/projeto-comunicacao/](../../projeto-comunicacao/README.md) foram atualizados. O `CLAUDE.md` não foi tocado, porque está com conflito de mesclagem pendente.
- **Nenhum código muda com esta ADR.**
