# 00 · Preparar o repositório para o módulo de RH

Use **só depois** de a Fase 1 do Alcance estar entregue e a ADR-0028 aceita.

```
A ADR-0028 (RH é módulo do Alcance) foi aceita. Integre a documentação do módulo
ao resto do repositório, sem escrever código:

1. Confira se o número 0028 está livre em docs/arquitetura/adr/ (os números 0022 a
   0025 não existem na pasta nem no índice; verifique as árvores de trabalho). Se
   estiver tomado, use o próximo livre e atualize todas as referências nesta pasta.
2. Mova docs/projeto-rh/03-arquitetura/adr-0028-rh-modulo-do-alcance.md para
   docs/arquitetura/adr/, mude a situação para "Aceita" com a data, e inclua a
   linha no índice docs/arquitetura/adr/README.md.
3. Acrescente a linha do módulo de RH em docs/README.md (fontes e derivados) e o
   aviso de colisão de prefixos: identificadores do RH levam o prefixo `RH:`.
4. Registre em docs/produto/decisoes-pendentes.md um item D-nn com o pedido do
   módulo de RH, apontando para docs/projeto-rh/, no formato da D-165 (Comunica).
5. Atualize docs/produto/roadmap.md com as fases RH 1 a RH 4 do plano.
6. Atualize o CLAUDE.md: parágrafo do módulo, a regra inegociável do RH (nenhum
   dado de pessoal em tela pedagógica; nenhuma avaliação de professor a partir de
   nota de aluno; nenhum cálculo de folha) e o agente `especialista-pessoal`.
7. Atualize docs/arquitetura/visao-geral.md, modelo-de-dados.md, api.md e
   seguranca-e-lgpd.md com as seções do módulo, apontando para esta pasta.

Não altere nenhuma regra do núcleo pedagógico. Ao fim, rode a skill `documentar` e
liste o que foi alterado.
```
