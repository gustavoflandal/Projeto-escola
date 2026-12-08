# Lastro — Prompt de início do projeto

> ⚠️ **Superado — não cole este prompt.** Ele foi escrito para o desenho de **produto separado** (raiz `/lastro` com `go.mod` próprio, bancos `lastro*`, variáveis `LASTRO_*`, portas 8091 e 5181), que a [ADR-0027](../../arquitetura/adr/0027-financeiro-modulo-do-alcance.md) substituiu em 2026-11-25. O [plano de projeto, versão 3](../03-planejamento/plano-de-projeto.md), descreve o módulo dentro do Alcance. Este prompt será reescrito junto com o contrato do MF0. Mantido só como histórico.

> Derivado de: `../03-planejamento/plano-de-projeto.md` (versão 2).

Prompt da primeira sessão de desenvolvimento do Lastro (fase 0 do plano). Feito para o Claude Code aberto na raiz do repositório `Projeto-Escolar-Alcance`, onde já existem o `CLAUDE.md`, as ADRs e o ambiente Docker.

**Antes de colar:** o `CLAUDE.md` diz para não escrever código do Lastro sem pedido explícito, e o roadmap põe o Lastro depois da Fase 1 do Alcance. Este prompt é o pedido explícito. Se a intenção for só registrar as decisões agora e codificar depois, cole apenas até o fim da etapa A.

---

```text
Pedido explícito: iniciar o Lastro, o produto financeiro acoplável ao Alcance. Vale tudo
o que o CLAUDE.md determina (documentação como pilar, regras inegociáveis, convenções,
"como trabalhar"). Use o agente especialista-lastro quando ajudar.

## Leia primeiro, nesta ordem
1. docs/projeto-lastro/docs/03-planejamento/plano-de-projeto.md
2. docs/projeto-lastro/docs/01-especificacao/adendo-01-internacionalizacao-e-configuracao.md
3. docs/projeto-lastro/docs/01-especificacao/especificacao-modulo-financeiro.md
4. docs/projeto-lastro/docs/02-estudos/ (os dois estudos: achados e quadro por país)
5. ADR-0001, ADR-0007, ADR-0008 e ADR-0017; D-07, D-13, D-40 e L-01 a L-06

## Decisões que o responsável já tomou em 2026-11-13 (ainda sem registro em docs/)
- O Lastro acompanha o Alcance: Brasil, Paraguai e Argentina, em português e espanhol.
- O Lastro tem um módulo de configuração com as regras de cada país, com alto grau de
  flexibilidade.
- A stack é a mesma do Alcance (ADR-0001).
- O banco de dados roda no Docker local (contêiner db do docker-compose.yml, porta 5450).

## Etapa A — registrar e perguntar. Nenhum código nesta etapa.
1. Registre as quatro decisões acima em docs/produto/entrevistas/2026-11-13-lastro-mercosul.md
   e em docs/produto/decisoes-pendentes.md. Inclua L-07 a L-15 do plano como itens
   abertos, com a recomendação de cada um.
2. Aponte contradições entre plano, adendo, especificação e as ADRs do Alcance.
3. Pergunte, em linguagem de negócio e com exemplo concreto, o que falta para fechar
   L-01, L-06, L-07, L-08 e L-09. Dê sua recomendação em cada uma.
4. Pare e espere as respostas.

## Etapa B — fundação. Só depois das respostas, e só a fase 0.
Não implemente nenhuma tela de negócio nem integração de fase 1.

1. ADR nova (skill nova-adr): "Lastro multipaís: perfil financeiro e dinheiro na menor
   unidade da moeda", a partir do adendo 01. Atualize a regra 13 do CLAUDE.md e os
   índices de docs/README.md na mesma entrega.
2. Contrato do marco em docs/arquitetura/marcos/lastro-m0-fundacao.md, antes do código.
3. Estrutura conforme L-08 (recomendado: /lastro com go.mod próprio), espelhando a do
   Alcance: cmd/servidor, internal/{dominio,calculo,perfil,servico,repositorio,
   transporte/api,dicionario,testebanco}, migracoes, web. Tarefas novas no Makefile e
   em scripts/tarefas.ps1. Variáveis LASTRO_*.
4. Banco conforme L-09 (recomendado: mesmo contêiner, papel "lastro" sem acesso aos
   bancos do Alcance, bancos lastro, lastro_teste e lastro_demo). O volume já existe:
   entregue o comando único de criação e também o script em scripts/db-init/ para
   volumes novos. Confira as portas livres antes de fixar 8091 e 5181, e documente em
   docs/engenharia/ambiente-de-desenvolvimento.md.
5. Pacote calculo por TDD, funções puras sobre int64, sem banco nem rede. Testes
   primeiro: CF-01 a CF-16, CF-20 a CF-32, CF-60 e CF-61, rodando em BRL, ARS e PYG.
   Testes de propriedade: a soma das parcelas é exatamente a anuidade; descontos
   contratuais nunca passam de 100%; nenhum valor fica negativo; nenhum resultado tem
   fração da menor unidade.
6. Pacote perfil: modelo Brasil e um modelo fictício só de teste (moeda sem decimais,
   reajuste livre); três classes de item (trava legal, padrão, livre); vigência por
   data; travamento dos itens estruturais na primeira parcela gerada. Testes CF-62 a
   CF-68 e CF-75. Os modelos Paraguai e Argentina entram marcados "a confirmar", só
   com os itens já conhecidos do adendo.
7. Teste de arquitetura CF-73: nenhum pacote fora de perfil compara o país.
8. Migrações do modelo de dados da especificação com as alterações da seção 8 do
   adendo: sem escola_id (ADR-0008), colunas *_valor em bigint, documento com tipo e
   número cifrado, restrição de banco para concessão com percentual OU valor.
9. Dicionário pt-BR e es com o mesmo mecanismo que o Alcance adotar no M10. Se o M10
   ainda não existir, não crie um mecanismo paralelo: pare e pergunte.

## Regras que não se negociam (além das do CLAUDE.md)
- Dinheiro é int64 na menor unidade da moeda. Nenhum float, nem em cálculo
  intermediário, coluna, API ou teste. Percentual é decimal exato.
- Regra de país só entra pelo perfil financeiro. Opções em lista fechada; nenhuma
  fórmula digitada pela escola; nenhum "if país" no negócio.
- Lançamento financeiro não se edita: corrige-se por lançamento compensatório.
- Mudança de configuração nunca altera o passado; o cálculo usa a regra vigente na
  data do fato.
- Nenhum estado, campo ou rota permite sanção pedagógica por dívida. Perfil pedagógico
  recebe 404 em qualquer rota financeira.
- O Lastro não importa pacote do Alcance, não lê os bancos do Alcance e compila sem ele.
- Parâmetro legal do Paraguai ou da Argentina não confirmado fica "a confirmar":
  não invente teto, prazo nem alíquota.

## Entregue ao fim
O que foi feito, o que ficou pendente, a saída da suíte de testes (conferindo que os
testes de integração rodaram, e não foram ignorados), os documentos atualizados e a
sugestão de prompt para a próxima sessão (bloco 1A da fase 1).
```

---

## Notas de uso

- **A sessão para na etapa A** porque cinco decisões mudam a estrutura do repositório, e porque as decisões de 13 de novembro ainda não estão registradas em `docs/`.
- **O cálculo vem primeiro** por ser a única parte que não depende de banco, provedor nem escola piloto, e por ser onde um erro custa mais caro.
- **O modelo fictício de teste** é o que garante, sem esperar o Paraguai, que nada no código depende de ser Brasil.
- **O dicionário espera o M10 do Alcance** para os dois produtos não nascerem com mecanismos de idioma diferentes.
- **Sessões seguintes:** um prompt por bloco do plano (1A, 1B, …), guardados nesta pasta e numerados, sempre com o que ler, o escopo fechado, as regras e o que entregar.
