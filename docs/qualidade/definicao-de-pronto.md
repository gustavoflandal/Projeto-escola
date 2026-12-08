# Definição de preparado e de pronto

## Preparado (DoR): uma história pode começar quando

- [ ] Cita os requisitos (`RF-…`, `RN-…`, `RNF-…`) que cobre
- [ ] Os critérios de aceite estão escritos, de preferência como casos `CT-…`
- [ ] Nenhuma decisão 🔴 em [decisoes-pendentes.md](../produto/decisoes-pendentes.md) a bloqueia
- [ ] As dependências de marco anterior estão prontas
- [ ] Para tela nova: comportamento em tablet e estados visuais definidos (consultar o projeto visual)

## Pronto (DoD): uma história termina quando

### Código
- [ ] Respeita as camadas: sem regra no transporte, sem SQL no serviço, sem HTTP no serviço
- [ ] Toda consulta é parametrizada
- [ ] Alterações em chamada, avaliação ou objetivo geram auditoria na mesma transação
- [ ] Nenhuma exclusão física de entidade com histórico
- [ ] Mensagens ao usuário em português do Brasil
- [ ] `make lint` sem avisos

### Testes
- [ ] Testes escritos **antes** ou junto, cobrindo os CTs da história
- [ ] Cobertura: 100% em `calculo`, ≥ 80% no pacote de serviço tocado
- [ ] Teste de autorização para toda rota nova (sem vínculo → 404; sem permissão → 403)
- [ ] `make test` verde localmente e na CI

### Interface (quando houver)
- [ ] Somente tokens de design; nenhuma cor solta
- [ ] Estados com letra; alvos de 44 px; foco visível
- [ ] Funciona em 1024 × 768 e 768 × 1024
- [ ] Navegável por teclado; axe-core sem violação
- [ ] **Capturas de tela geradas** (`ferramentas/telas`) e versionadas em `docs/telas/<marco>/`, nos temas claro e escuro e em tablet, com dados fictícios. O responsável valida as telas por elas, sem executar o sistema (pedido de 2026-10-26)

### Revisão e documentação
- [ ] Revisado com a skill `revisao-pr`. Mudanças no cálculo passam pelo `guardiao-calculo`; rotas novas, pelo `seguranca-lgpd`
- [ ] [rastreabilidade.md](../rastreabilidade.md) atualizada
- [ ] Nova decisão estrutural registrada como ADR
- [ ] Endpoints novos refletidos em [api.md](../arquitetura/api.md)
