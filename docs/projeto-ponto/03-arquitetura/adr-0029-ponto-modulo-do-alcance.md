# 0029 · O Ponto é um módulo do Alcance, com dois níveis de conformidade, marcação imutável e coletor próprio

> **Esta ADR é uma proposta e está nesta pasta, não em `docs/arquitetura/adr/`.** Aceita, é movida para lá e incluída no índice. Antes de mover, confira se o número está livre: os números 0022 a 0025 não existem na pasta nem no índice, e o 0028 está proposto pelo [módulo de RH](../../projeto-rh/03-arquitetura/adr-0028-rh-modulo-do-alcance.md).

- **Situação:** Proposta (desenho; aguarda o responsável)
- **Data:** 2026-12-05
- **Origem:** pedido do responsável em 2026-12-05 ("crie uma outra pasta para 'projeto-ponto' … este módulo tem de estar em sincronismo com o rh … inclua os módulos no sistema e também o apk específico para registro do ponto"); decisões [T-01](../04-projeto/decisoes-pendentes.md#t-01--nível-de-conformidade), [T-02](../04-projeto/decisoes-pendentes.md#t-02--ordem-entre-o-rh-e-o-ponto) e [T-05](../04-projeto/decisoes-pendentes.md#t-05--tecnologia-do-apk-coletor)

## Contexto

O [módulo de RH](../../projeto-rh/README.md), desenhado horas antes neste mesmo dia, previa um subdomínio de ponto (`RFP-PON-*`) com escala, apontamento diário e banco de horas. O responsável promoveu o assunto a módulo próprio, com aplicativo de registro, e determinou sincronismo com o RH.

Três forças tornam o assunto grande demais para um subdomínio:

1. **Valor probatório.** Registro de jornada é documento usado em fiscalização e em processo trabalhista. Um apontamento editável — como o `apontamento` previsto no RH — não serve: quem pode alterar o registro invalida o registro. Isso exige imutabilidade, numeração sem lacuna e cadeia de integridade, que são decisões de arquitetura, não de tela.
2. **Conformidade com regra própria.** A Portaria MTP 671/2021 define o que é um registrador eletrônico de ponto, o que ele precisa produzir (AFD, AEJ, comprovante por marcação, espelho) e o que exige do **fornecedor do programa** — registro no INPI, atestado técnico, termo de responsabilidade e assinatura com certificado ICP-Brasil ([conformidade](../01-estudo/conformidade-portaria-671.md), tudo a confirmar com advogado). Assumir isso é uma decisão de negócio do responsável, com responsabilidade pessoal, não um item de backlog.
3. **Coletor é outro produto de interface.** Registrar ponto acontece no portão, em pé, às 6h30, sem rede, às vezes num tablet compartilhado na parede. Nada disso cabe nas telas do Alcance, e as exigências (fila offline que não se perde, localização confiável, câmera, tela travada) não são as do Alcance Comunica.

E há a particularidade que justifica o módulo existir dentro do Alcance e não ser comprado de terceiro: **o Alcance sabe quais aulas o professor tinha, quais foram dadas e quando houve substituição**. A jornada docente prevista nasce da grade; a aula dada é evidência; a substituição registrada no RH vira jornada esperada. Nenhum sistema de ponto genérico tem acesso a isso, e nenhum sabe o que é hora-atividade.

## Decisão

1. **O Ponto é um módulo do Alcance.** Mesmo repositório, binário, banco e implantação; ligado por escola, **desligado por padrão**. No código, o pacote é `ponto`. Não há produto separado nem integração por eventos.
2. **O Ponto depende do RH e não funciona sem ele.** O RH é dono do funcionário, do vínculo, da jornada contratada, da lotação, das ausências, das férias, da substituição e da apuração para a folha. O Ponto é dono da escala, da marcação, do previsto, do tratamento, do espelho, do banco de horas e dos arquivos de registro. **Um dono por fato, sem cópia de dado**, pela interface explícita da [fronteira](sincronismo-com-o-rh.md). A dependência é só num sentido: `ponto` → `pessoal`.
3. **A marcação é imutável, em qualquer nível de conformidade.** Somente inserção, garantida por gatilho no banco; nenhum papel, nenhuma rota e nenhuma migração a altera. Correção existe como **ajuste**: registro novo que aponta para a marcação original, com motivo, autor e aprovação, visível ao funcionário no espelho.
4. **NSR por escola e cadeia de hash SHA-256 desde o primeiro marco**, mesmo no nível 1 e mesmo sem valor legal, para que a quebra seja detectável e para que subir de nível não exija recriar o passado.
5. **A hora oficial é a do servidor.** A hora do aparelho é dado, não verdade: fica registrada ao lado, com a deriva medida, e marcação offline é identificada como tal.
6. **Dois níveis de conformidade, por configuração visível.** **Nível 1 (padrão):** controle interno de jornada e programa de tratamento, inclusive sobre AFD **importado** do relógio que a escola já tem; nenhuma tela, arquivo ou material comercial usa os termos AFD, AEJ ou comprovante de registro de ponto, e toda exportação declara que não substitui registrador eletrônico onde ele for exigido. **Nível 2 (opcional, marco próprio):** REP-P conforme a Portaria, com AFD e AEJ assinados, comprovante por marcação e espelho no formato exigido — só por decisão explícita do responsável, com advogado, porque o torna fornecedor de REP-P perante cada escola.
7. **O módulo apura tempo, nunca dinheiro.** Nenhuma coluna monetária em nenhuma tabela. Horas e dias vão ao RH; o RH apura; o RH exporta à folha; a folha calcula valores. O Ponto **não** fala com sistema de folha.
8. **Coletor próprio, separado do Alcance Comunica**, com dois modos: **pessoal** (celular do funcionário) e **totem** (aparelho compartilhado da escola). Compilado à parte (`web/src/coletor`), sem nenhuma tela do Alcance, com escopo de API restrito a `/api/v1/coletor/…`.
9. **O totem é um aparelho, não uma pessoa.** Papel próprio `ponto_totem`, credencial do aparelho, revogável, com permissão apenas de criar marcação: não lista funcionário, não lê espelho, não vê cadastro. É o único papel novo que o módulo cria; todos os outros são os do RH.
10. **Distribuição do APK como o responsável já decidiu para o Comunica** (C-17 e C-22): por link, de uma pasta na instância da escola, sem loja, assinado com chave única guardada fora do repositório, um APK por escola gerado por script. A **tecnologia** divergirá do Comunica quando o modo totem e as defesas contra fraude entrarem: a casca web não detecta localização simulada, não fixa a tela e não garante a fila offline. Proposta: `MT3` com coletor web instalável e casca web; `MT4` com casca nativa, validada em protótipo antes de qualquer promessa.
11. **Localização só no instante da marcação**, com a coordenada **fora do hash** para poder ser apagada antes da marcação, retenção curta e nenhuma consulta de trajeto. Marcação fora da cerca é aceita e sinalizada, **nunca bloqueada**.
12. **Biometria facial opcional, desligada por padrão**, com consentimento registrado e método alternativo sempre disponível; o modelo facial fica cifrado **no aparelho**, a comparação é local e a imagem é descartada após a comparação. O servidor nunca guarda modelo nem imagem.
13. **Nenhum dado de ponto em tela pedagógica, nada visível à família, nenhum ranking de pontualidade.** Nenhum pacote pedagógico importa `ponto`.
14. **Nada de regra trabalhista no código:** tudo no perfil de jornada, versionado, com instantâneo congelado no fechamento. Primeira entrega com o modelo Brasil; outros países por configuração.
15. **Migrações aditivas.** A única coluna nova em tabela pedagógica é `escola.ponto_ligado`. A migração `pessoal_ponto`, prevista no RH, **não é criada**: suas tabelas nascem aqui, com imutabilidade.
16. **O desenvolvimento começa depois do módulo de RH**, que começa depois da Fase 1 do Alcance.

## Alternativas consideradas

| Alternativa | Por que não |
| --- | --- |
| Manter o ponto como subdomínio do RH, como estava | O apontamento do RH é editável, e registro de jornada editável não tem valor. Além disso, coletor, conformidade e imutabilidade não cabem num subdomínio |
| Produto separado, com banco próprio | Perde o que o torna único: a grade, a aula dada e a substituição. Exigiria copiar quadro, vínculo e ausências — duas verdades sobre a mesma pessoa |
| Nascer como REP-P (nível 2 desde o início) | Registro no INPI, certificado ICP-Brasil, leiautes oficiais e responsabilidade de fornecedor antes de existir uma escola pagando. Atrasaria tudo e colocaria risco pessoal no responsável sem retorno |
| Nunca buscar conformidade | Fecharia a porta das escolas obrigadas ao registro, que são as maiores. O nível 2 fica desenhado e dormindo |
| Integrar um sistema de ponto de mercado por API | Dois fornecedores, dois contratos, e o dado de jornada fora do alcance do Alcance. Perderia a jornada derivada da grade, que é o diferencial. Fica como alternativa se o responsável recusar o módulo |
| Marcação editável com registro de alteração | Mais simples, e inútil: o valor do registro está em não poder mudar |
| Bloquear marcação fora da cerca, como o mercado faz | Penaliza passeio, formação e visita — trabalho legítimo fora da escola |
| Biometria no servidor, para funcionar em qualquer aparelho | Cria uma base biométrica de adultos no mesmo banco que guarda nota de menor. Risco desproporcional ao ganho |
| Um coletor só, dentro do Alcance Comunica | Mistura público (famílias) com registro de jornada; e o totem não pode conter nada além do registro |

## Consequências

- **Positivas:**
  - a escola troca a folha de ponto assinada em bloco por um registro com valor probatório, e o funcionário passa a ter espelho e direito de contestar;
  - a jornada docente deixa de ser digitada: vem da grade, do calendário e das substituições, o que nenhum concorrente consegue;
  - o caminho do AFD importado dá valor imediato sem risco regulatório, para a escola que já tem relógio;
  - o módulo herda sessão, auditoria, anexos, idiomas, tokens, paginação e a esteira de testes do Alcance;
  - o nível 2 fica a um marco de distância, sem reescrita, por causa da decisão 4;
  - fecha o ciclo da plataforma única: pedagógico, comunicação, financeiro, pessoal e jornada num só fornecedor.
- **Negativas e custos:**
  - mais um módulo para um desenvolvedor solo, depois de outros quatro;
  - **código Android de verdade** quando o modo totem entrar, diferente do Comunica;
  - a imutabilidade é implacável: erro de desenho na marcação não se corrige com `UPDATE`, e migração de dado errado exige ajuste, não conserto;
  - localização e biometria elevam o risco de privacidade do produto inteiro, e exigem aviso de privacidade específico e, na biometria, parecer jurídico;
  - o banco passa a guardar documento com valor em processo trabalhista: backup e retenção deixam de ser detalhe;
  - a dependência `ponto` → `pessoal` significa que um defeito no RH para o ponto, e vice-versa dentro do mesmo processo;
  - o risco comercial de alguém da equipe ou do marketing escrever "conforme a Portaria 671" antes do `MT8` é real, e por isso a `RNT-19` é regra de código e de revisão.
- **Em aberto, para a revisão e para o contrato do `MT0`:**
  - como o serializador do NSR se comporta com 60 marcações em 60 segundos, e se a cadeia deve ser por escola ou por aparelho;
  - se a coordenada fora do hash é suficiente para permitir apagá-la sem enfraquecer a prova;
  - como o motor de auditoria registra o autor quando o autor é um **aparelho** (`ponto_totem`), problema parecido com o que a ADR-0026 deixou em aberto para a conta de família;
  - qual o procedimento de troca de celular do funcionário sem perder a fila pendente;
  - se o espelho, no nível 1, deve ou não ser assinado eletronicamente pelo funcionário, e com qual valor.
- **O que muda nos documentos, quando aceita:** a [migração dos requisitos do RH](sincronismo-com-o-rh.md#5-o-que-muda-na-documentação-do-rh); `docs/README.md`; `docs/arquitetura/visao-geral.md`, `modelo-de-dados.md`, `api.md` e `seguranca-e-lgpd.md`; `produto/roadmap.md`; `produto/decisoes-pendentes.md`; e o `CLAUDE.md`, com a regra inegociável da marcação imutável. Nesta data, **nada fora de `docs/projeto-ponto/` foi alterado**.
- **Nenhum código muda com esta ADR.**
