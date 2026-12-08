// Catálogo das telas fotografadas em cada marco (ver capturar.mjs).
//
// Cada tela: arquivo (nome base), titulo, descricao, papel (e-mail da conta de
// demonstração; ausente = sem login), rota (texto ou função que recebe as turmas
// de GET /eu e devolve a rota), acao (opcional: interação antes da foto) e
// variantes (padrão: claro-1024, escuro-1024, claro-768).

export const SENHA_DEMO = "Demonstracao-2026";

const ADMIN = "admin@demo.alcance";
const COORD = "coordenacao@demo.alcance";
const REGENTE = "helena@demo.alcance";
const ESPECIALISTA = "rafael@demo.alcance";
const PROF_7A = "laura@demo.alcance";
const PROF_2027 = "beatriz@demo.alcance";

const comTurma =
  (caminho, extra = "") =>
  (turmas) =>
    `${caminho}?turma=${turmas[0]?.id ?? ""}${extra}`;
const naTurma =
  (nome, caminho, extra = "") =>
  (turmas) =>
    `${caminho}?turma=${turmas.find((t) => t.nome === nome)?.id ?? ""}${extra}`;

const m0 = [
  {
    arquivo: "01-entrar",
    titulo: "Entrar",
    descricao:
      "Tela de entrada. Erro de credenciais e bloqueio têm a mesma mensagem (ADR-0010).",
    rota: "/entrar",
  },
  {
    arquivo: "02-amostra-estados",
    titulo: "Amostra dos estados",
    descricao:
      "Todas as células de estado (A, NA, NAV, P, F, FJ, sem lançamento) com letra e contraste AA (ADR-0011).",
    rota: "/amostra-estados",
  },
];

const m1 = [
  ...m0.map((t) => ({ ...t, variantes: ["claro-1024", "escuro-1024"] })),
  {
    arquivo: "03-painel-regente",
    titulo: "Painel da regente",
    descricao:
      "Cabeçalho com navegação por perfil e seletor de contexto já preenchido com a turma 4ºB.",
    papel: REGENTE,
    rota: comTurma("/"),
  },
  {
    arquivo: "04-admin-escola",
    titulo: "Administração — Escola",
    descricao:
      "Dados da escola e parâmetros de cálculo (ADR-0009), explicados em linguagem de professora.",
    papel: ADMIN,
    rota: "/admin?aba=escola",
  },
  {
    arquivo: "05-admin-disciplinas",
    titulo: "Administração — Disciplinas",
    descricao: "Catálogo de disciplinas na ordem do boletim.",
    papel: ADMIN,
    rota: "/admin?aba=disciplinas",
    variantes: ["claro-1024", "claro-768"],
  },
  {
    arquivo: "06-admin-usuarios",
    titulo: "Administração — Usuários",
    descricao:
      "Contas, perfis e situação, com busca por nome ou e-mail e 25 contas por página (ADR-0013). A senha temporária de uma conta nova aparece uma única vez.",
    papel: ADMIN,
    rota: "/admin?aba=usuarios",
  },
  {
    arquivo: "07-admin-anos-letivos",
    titulo: "Administração — Anos letivos",
    descricao:
      "Anos letivos do banco de demonstração: 2026, com os quatro bimestres e os dias previstos (49, 53, 48, 52), e 2027 (6 períodos) e 2028, que existem para as capturas do M8.",
    papel: ADMIN,
    rota: "/admin?aba=anos-letivos",
    variantes: ["claro-1024", "claro-768"],
  },
  {
    arquivo: "08-admin-turmas",
    titulo: "Administração — Turmas e vínculos",
    descricao:
      'Turmas com regente (4ºB, 5ºA) e por disciplina (7ºA, sem regente; ADR-0014), com as disciplinas vinculadas aos professores (Educação Física "a definir").',
    papel: ADMIN,
    rota: "/admin?aba=turmas",
    // A lista abre no ano mais recente (o banco de demonstração tem 2027 e 2028 desde o M8); as turmas do 4ºB são de 2026.
    acao: async (page) => {
      await page.getByLabel("Ano letivo").selectOption({ label: "2026" });
      await page.getByText("Nenhuma turma neste ano").first().waitFor({ state: "hidden", timeout: 10000 });
      await page.waitForTimeout(300);
    },
  },
  {
    arquivo: "09-admin-coordenacao",
    titulo: "Administração vista pela coordenação",
    descricao: "A coordenação lê tudo, sem nenhuma ação de escrita.",
    papel: COORD,
    rota: "/admin?aba=turmas",
    // A lista abre no ano mais recente (o banco de demonstração tem 2027 e 2028 desde o M8); as turmas do 4ºB são de 2026.
    acao: async (page) => {
      await page.getByLabel("Ano letivo").selectOption({ label: "2026" });
      await page.getByText("Nenhuma turma neste ano").first().waitFor({ state: "hidden", timeout: 10000 });
      await page.waitForTimeout(300);
    },
    variantes: ["claro-1024"],
  },
  {
    arquivo: "10-alunos-regente",
    titulo: "Alunos — regente",
    descricao:
      "Lista da turma com número, nome e nascimento; ações de inclusão, renumeração e desativação.",
    papel: REGENTE,
    rota: comTurma("/alunos"),
  },
  {
    arquivo: "11-alunos-inativos",
    titulo: "Alunos — com os desativados",
    descricao: "Aluno desativado continua no histórico, com a data de saída.",
    papel: REGENTE,
    rota: comTurma("/alunos"),
    acao: async (page) => {
      await page.getByLabel("Mostrar alunos que saíram da turma").check();
      await page.waitForTimeout(400);
    },
    variantes: ["claro-1024"],
  },
  {
    arquivo: "12-responsaveis",
    titulo: "Responsáveis do aluno — regente",
    descricao:
      "Painel de responsáveis com o principal, telefone e e-mail (D-07).",
    papel: REGENTE,
    rota: comTurma("/alunos"),
    acao: async (page) => {
      await page
        .getByRole("button", { name: /respons/i })
        .first()
        .click();
      await page.waitForTimeout(500);
    },
    variantes: ["claro-1024", "claro-768"],
  },
  {
    arquivo: "13-alunos-especialista",
    titulo: "Alunos — professor de Língua Inglesa",
    descricao:
      "O especialista consulta a turma sem ações de escrita e sem os contatos dos responsáveis.",
    papel: ESPECIALISTA,
    rota: comTurma("/alunos"),
    acao: async (page) => {
      await page
        .getByRole("button", { name: /respons/i })
        .first()
        .click();
      await page.waitForTimeout(500);
    },
    variantes: ["claro-1024"],
  },
  {
    arquivo: "14-calendario",
    titulo: "Calendário da turma",
    descricao:
      "Dias letivos do 1º bimestre, Carnaval como não letivo e totais contra o previsto (RF-CAL-04).",
    papel: REGENTE,
    rota: comTurma("/calendario", "&periodo=1"),
  },
  {
    arquivo: "15-alunos-coordenacao-7a",
    titulo: "Alunos do 7ºA — coordenação",
    descricao:
      "Turma por disciplina: sem regente, a coordenação cadastra e altera os alunos (ADR-0014). Com 28 alunos, a lista é paginada (ADR-0013).",
    papel: COORD,
    rota: naTurma("7ºA", "/alunos"),
  },
  {
    arquivo: "16-alunos-professor-7a",
    titulo: "Alunos do 7ºA — professora de Matemática",
    descricao:
      "Na turma por disciplina, cada professor consulta a turma sem ações de escrita.",
    papel: PROF_7A,
    rota: naTurma("7ºA", "/alunos"),
    variantes: ["claro-1024"],
  },
];

// M2: o relógio do servidor está em outubro de 2026; as rotas fixam datas do 1º bimestre,
// em que o banco de demonstração tem chamadas e conteúdos (ferramentas/demo).
const m2 = [
  {
    arquivo: "01-chamada-regente",
    titulo: "Chamada do dia — regente (4ºB)",
    descricao:
      'Segunda-feira 16/03/2026, ainda sem marcação: cartões grandes com número, nome, letra e estado por extenso; "Todos presentes" e rodapé com os totais do servidor. Abaixo de 1024 px, coluna única.',
    papel: REGENTE,
    rota: naTurma("4ºB", "/chamada", "&data=2026-03-16"),
  },
  {
    arquivo: "02-chamada-justificativa",
    titulo: "Chamada — falta justificada",
    descricao:
      'Chamada de 10/03/2026 com o campo de motivo aberto (botão "Justificar", que só aparece na linha que precisa). O motivo é obrigatório.',
    papel: REGENTE,
    // 10/03/2026: o 3º aluno (numero 3) tem falta justificada fixa no seed
    // (ferramentas/demo/diario.go, mapa `justificativas`) — diferente de 12/03,
    // que é "chamada parcial" e não garante nenhuma falta entre os 6 primeiros.
    rota: naTurma("4ºB", "/chamada", "&data=2026-03-10"),
    acao: async (page) => {
      await page.waitForSelector(".chamada__linhas", { timeout: 10000 });
      // M23 (T10): "Justificar" só aparece na linha com falta (F) ou falta
      // justificada (FJ) — o rótulo acessível muda conforme o estado.
      await page
        .getByRole("button", { name: /^Justificar/ })
        .first()
        .click();
      await page.waitForTimeout(300);
    },
    variantes: ["claro-1024", "claro-768"],
  },
  {
    arquivo: "03-chamada-dia-nao-letivo",
    titulo: "Chamada — dia não letivo",
    descricao:
      "Carnaval (16/02/2026): a tela explica o motivo e, para quem gere a turma, oferece o atalho ao calendário (H-204).",
    papel: REGENTE,
    rota: naTurma("4ºB", "/chamada", "&data=2026-02-16"),
    variantes: ["claro-1024"],
  },
  {
    arquivo: "04-chamada-especialista",
    titulo: "Chamada vista pelo professor de Língua Inglesa",
    descricao:
      "Na turma com regente, o especialista consulta a chamada sem botões (CT-22): só o regente lança.",
    papel: ESPECIALISTA,
    rota: naTurma("4ºB", "/chamada", "&data=2026-03-13"),
    variantes: ["claro-1024"],
  },
  {
    arquivo: "05-chamada-7a-matematica",
    titulo: "Chamada do 7ºA — professora de Matemática",
    descricao:
      'Turma por disciplina (ADR-0015): escolha da aula do dia, com a aula da professora pré-selecionada; as aulas de outras disciplinas aparecem como "somente consulta".',
    papel: PROF_7A,
    rota: naTurma("7ºA", "/chamada", "&data=2026-03-16"),
    variantes: ["claro-1024", "claro-768"],
  },
  {
    arquivo: "06-grade-mensal",
    titulo: "Grade mensal da chamada — 4ºB, março",
    descricao:
      "Aluno × dia com a letra em cada célula, primeira coluna fixa e contagens por linha e por coluna vindas do servidor (sem percentual: a frequência é do M5).",
    papel: REGENTE,
    rota: naTurma("4ºB", "/chamada/grade", "&mes=2026-03"),
  },
  {
    arquivo: "07-conteudo",
    titulo: "Conteúdo diário — 4ºB",
    descricao:
      'Conteúdos do 1º bimestre com busca sem acento e disciplinas marcadas (RF-CON-03); "Registrar conteúdo" abre o editor da data.',
    papel: REGENTE,
    rota: naTurma("4ºB", "/conteudo", "&periodo=1"),
    variantes: ["claro-1024", "claro-768"],
  },
  {
    arquivo: "08-grade-horaria-coordenacao",
    titulo: "Grade horária do 7ºA — coordenação",
    descricao:
      'Dia da semana × aula, com a disciplina e o professor de cada posição; sábado só aparece se tiver aula. A coordenação cadastra novas versões ("vale a partir de"); os professores só consultam.',
    papel: COORD,
    rota: naTurma("7ºA", "/grade-horaria"),
  },
  {
    arquivo: "09-painel-pendencias",
    titulo: "Painel da regente — pendências",
    descricao:
      "Aulas até hoje sem chamada lançada ou sem conteúdo, da mais recente para a mais antiga, com atalhos (H-209). Paginado no servidor (ADR-0013). O servidor das capturas usa o relógio real (outubro de 2026), e a demonstração só lançou até 13/3: por isso todo o restante do 1º bimestre aparece pendente.",
    papel: REGENTE,
    rota: naTurma("4ºB", "/"),
    variantes: ["claro-1024", "claro-768"],
  },
  {
    arquivo: "10-aula-extra",
    titulo: "Chamada do 7ºA — aula extra de Matemática",
    descricao:
      'Sexta-feira 13/03/2026 com a escola permitindo aula extra (D-25): a 6ª aula é uma aula extra de Matemática, criada no dia fora da grade horária. A marca "extra" aparece por escrito no seletor de aulas e no título; enquanto a aula está vazia, há o botão "Excluir aula extra". O botão "Aula extra" cria outra, pedindo a disciplina.',
    papel: PROF_7A,
    rota: naTurma("7ºA", "/chamada", "&data=2026-03-13&aula=6"),
    variantes: ["claro-1024", "claro-768"],
  },
  {
    arquivo: "11-admin-escola-aula-extra",
    titulo: "Administração — Escola, opção de aula extra",
    descricao:
      'A opção "Permitir aula extra fora da grade horária" (D-25) explica os dois comportamentos: marcada, o professor cria a aula extra de reposição no dia; desmarcada, só as aulas da grade, ajustada pela coordenação. A coordenação vê o parâmetro em leitura.',
    papel: ADMIN,
    rota: "/admin?aba=escola",
    // Foca a opção: o anel de foco e a explicação dos dois comportamentos ficam
    // no centro da foto (sem isso seria idêntica à do M1).
    acao: async (page) => {
      const caixa = page.getByLabel("Permitir aula extra fora da grade horária");
      await caixa.waitFor({ timeout: 10000 });
      await caixa.focus();
      await page.waitForTimeout(200);
    },
    variantes: ["claro-1024"],
  },
];

// M3: objetivos de aprendizagem e grade de avaliação.
// A rota usa a turma 7ºA (por disciplina) com a professora de Matemática.
const naTurma7A = (caminho, extra = "", periodo = 1) =>
  (turmas) =>
    `${caminho}?turma=${turmas.find((t) => t.nome === "7ºA")?.id ?? ""}&periodo=${periodo}&disciplina=${turmas.find((t) => t.nome === "7ºA")?.disciplinas?.[0]?.id ?? ""}${extra}`;

// Desde o M23 (T7), o seletor de turma/período/disciplina fica dentro do painel que o
// botão "Trocar" da barra de contexto abre, em qualquer largura (antes era só no
// compacto). Por isso toda escolha de disciplina abre o painel antes, e fecha com
// Escape depois, para a captura não sair com o painel aberto por cima da tela.
const abrirContexto = async (page) => {
  const trocar = page.getByRole("button", { name: "Trocar" });
  if (await trocar.count()) {
    await trocar.first().click();
  }
};

const fecharContexto = async (page) => {
  await page.keyboard.press("Escape");
  await page.waitForTimeout(150);
};

const escolherDisciplina = async (page) => {
  await abrirContexto(page);
  const selDisc = page.getByLabel("Disciplina");
  await selDisc.waitFor({ timeout: 8000 });
  await selDisc.selectOption({ index: 1 });
  await fecharContexto(page);
};

// As abas da tela de avaliação são role="tab" (web/src/paginas/avaliacao/
// PaginaAvaliacao.tsx). Depois do clique, espera o painel correspondente
// aparecer: sem essa conferência, um clique que não surte efeito passa
// despercebido e a foto sai da aba de base.
const abrirAba = async (page, nome, painel = nome) => {
  const aba = page.getByRole("tab", { name: nome, exact: true });
  await aba.waitFor({ timeout: 10000 });
  await aba.click();
  await page.getByRole("tabpanel", { name: painel, exact: true }).waitFor({ timeout: 10000 });
  await page.waitForTimeout(400);
};

const m3 = [
  {
    arquivo: "01-objetivos-professor",
    titulo: "Objetivos da disciplina — professora de Matemática (7ºA)",
    descricao:
      "Tabela de conteúdos do bimestre com os objetivos vinculados e o botão Incluir objetivo no fim de cada linha; abaixo, a lista de objetivos com taxa de êxito e botões de editar/desativar. Bimestre aberto.",
    papel: PROF_7A,
    rota: naTurma("7ºA", "/objetivos", "&periodo=1"),
    acao: async (page) => {
      await escolherDisciplina(page);
      await page.getByRole("table").waitFor({ timeout: 10000 });
      await page.waitForTimeout(300);
    },
    variantes: ["claro-1024"],
  },
  {
    arquivo: "02-objetivos-editor-inline",
    titulo: "Objetivos — edição inline do primeiro objetivo",
    descricao:
      "Campo de texto no lugar da descrição, com botões Salvar e Cancelar visíveis. Enter salva; Esc cancela.",
    papel: PROF_7A,
    rota: naTurma("7ºA", "/objetivos", "&periodo=1"),
    acao: async (page) => {
      await escolherDisciplina(page);
      // Aguarda a lista de objetivos carregar
      await page.waitForSelector('[aria-label^="Editar:"]', { timeout: 10000 });
      await page.getByRole("button", { name: /editar:/i }).first().click();
      await page.waitForTimeout(300);
    },
    variantes: ["claro-1024"],
  },
  {
    arquivo: "02b-objetivos-incluir",
    titulo: "Objetivos — cadastro de objetivo a partir de um conteúdo",
    descricao:
      "Clique em Incluir objetivo na primeira linha da tabela de conteúdos: o cadastro abre com o conteúdo de origem, descrição e referência.",
    papel: PROF_7A,
    rota: naTurma("7ºA", "/objetivos", "&periodo=1"),
    acao: async (page) => {
      await escolherDisciplina(page);
      const botao = page.getByRole("button", { name: /incluir objetivo/i }).first();
      await botao.waitFor({ timeout: 10000 });
      await botao.click();
      await page.waitForTimeout(300);
    },
    variantes: ["claro-1024"],
  },
  {
    arquivo: "03-grade-avaliacao",
    titulo: "Grade de avaliação — 7ºA · Matemática · 1º bimestre",
    descricao:
      "Grade objetivo × aluno preenchida: células A (verde), NA (âmbar) e NAV (neutro) com a letra sempre visível; linha de nota e coluna de taxa de êxito; indicador de salvamento.",
    papel: PROF_7A,
    rota: naTurma7A("/avaliacao"),
    variantes: ["claro-1024", "escuro-1024", "claro-768"],
  },
  {
    arquivo: "04-grade-fechada",
    titulo: "Grade de avaliação — 2º bimestre encerrado",
    descricao:
      "Grade em leitura após o encerramento do bimestre: aviso no topo, células sem botão, linha de nota congelada com fundo diferente.",
    papel: PROF_7A,
    // O demo fecha os períodos 2 e 3 de Matemática no 7ºA (ferramentas/demo/painel.go).
    rota: naTurma7A("/avaliacao", "", 2),
    acao: async (page) => {
      await page.getByText(/Fechado em/).first().waitFor({ timeout: 10000 });
      await page.getByRole("grid").first().waitFor({ timeout: 10000 });
      await page.waitForTimeout(300);
    },
    variantes: ["claro-1024"],
  },
  {
    arquivo: "05-painel-fechamento",
    titulo: "Painel de encerramento — com pendências NAV",
    descricao:
      "Painel aberto mostrando objetivos com alunos NAV, com os botões 'Desativar objetivo' e 'Marcar todos como NA'. O botão 'Confirmar encerramento' fica desabilitado enquanto há pendências.",
    papel: PROF_7A,
    rota: naTurma("7ºA", "/objetivos", "&periodo=1"),
    acao: async (page) => {
      await escolherDisciplina(page);
      // Aguarda o botão de encerrar aparecer (só aparece com objetivos)
      await page.waitForSelector('button:has-text("Encerrar bimestre")', { timeout: 10000 });
      await page.getByRole("button", { name: /encerrar bimestre/i }).click();
      await page.waitForTimeout(600);
    },
    variantes: ["claro-1024"],
  },
];

// M4: anexos pedagógicos.
// Usa a turma 4ºB (Helena, regente) e o 1º bimestre.
const naTurma4B = (caminho, extra = "") =>
  (turmas) => {
    const t = turmas.find((t) => t.nome === "4ºB");
    return `${caminho}?turma=${t?.id ?? ""}&periodo=1&disciplina=${t?.disciplinas?.[0]?.id ?? ""}${extra}`;
  };

// Desde a D-37 o objetivo nasce do conteúdo diário, e a galeria de evidências
// vive no registro do conteúdo (/conteudo), não mais na lista de objetivos. O
// demo anexa duas imagens e um PDF ao conteúdo do 4ºB de 10/02.
const abrirGaleriaDoConteudo = async (page) => {
  const botao = page.getByRole("button", { name: "Visualizar atividade-alunos.png" }).first();
  await botao.waitFor({ timeout: 10000 });
  await botao.scrollIntoViewIfNeeded();
  await page.waitForFunction(
    () => [...document.querySelectorAll(".galeria__miniatura-btn img")].every((i) => i.complete && i.naturalWidth > 0),
    { timeout: 8000 },
  );
  return botao;
};

const m4 = [
  {
    arquivo: "01-conteudo-com-galeria",
    titulo: "Conteúdo diário — galeria de anexos",
    descricao:
      "Conteúdo diário do 4ºB (10/02, o primeiro da lista) com a galeria de anexos do registro: duas miniaturas PNG e um ícone de PDF com nome e categoria.",
    papel: REGENTE,
    rota: naTurma("4ºB", "/conteudo", "&periodo=1"),
    acao: async (page) => {
      await abrirGaleriaDoConteudo(page);
      await page.getByRole("button", { name: /roteiro-de-leitura-4b\.pdf/ }).first().waitFor({ timeout: 8000 });
      await page.waitForTimeout(400);
    },
    variantes: ["claro-1024", "claro-768"],
  },
  {
    arquivo: "02-lightbox-imagem",
    titulo: "Lightbox — visualização em tamanho real",
    descricao:
      "Overlay escuro com a imagem em tamanho real, botão × no canto superior direito e legenda com nome do arquivo. Teclas ← → navegam entre anexos; Escape fecha.",
    papel: REGENTE,
    rota: naTurma("4ºB", "/conteudo", "&periodo=1"),
    acao: async (page) => {
      const botao = await abrirGaleriaDoConteudo(page);
      await botao.click();
      await page.locator("dialog.galeria-lightbox[open]").waitFor({ state: "attached", timeout: 8000 });
      await page.waitForFunction(() => [...document.querySelectorAll("dialog.galeria-lightbox img")].every((i) => i.complete && i.naturalWidth > 0), { timeout: 8000 });
      await page.waitForTimeout(600);
    },
    variantes: ["claro-1024"],
  },
  {
    arquivo: "03-arquivos-turma",
    titulo: "Arquivos da turma — 4ºB",
    descricao:
      "Página /turmas/:id/anexos com a galeria de arquivos de turma: calendário e cronograma organizados por categoria. Botão 'Adicionar arquivo' no canto superior.",
    papel: REGENTE,
    rota: (turmas) => {
      const id = turmas.find((t) => t.nome === "4ºB")?.id ?? "";
      return `/turmas/${id}/anexos`;
    },
    variantes: ["claro-1024", "escuro-1024", "claro-768"],
  },
];

// M5: médias, boletim e análise mínima.
const m5 = [
  {
    arquivo: "01-quadro-medias",
    titulo: "Quadro de médias — turma 4ºB",
    descricao:
      "Tabela aluno x disciplina com notas por período, nota final e badge de situação em texto. Desde o M8 as notas não são coloridas por valor (o cliente não compara nota); sem dados exibe '—'.",
    papel: REGENTE,
    rota: (turmas) => {
      const id = turmas.find((t) => t.nome === "4ºB")?.id ?? "";
      return `/turmas/${id}/quadro`;
    },
    variantes: ["claro-1024", "escuro-1024", "claro-768"],
  },
  {
    arquivo: "02-boletim-individual",
    titulo: "Boletim individual — aluno da 4ºB",
    descricao:
      "Boletim com notas por bimestre, media anual, faltas '7 (2 just.)', frequencia e resultado. Nota null exibe '--'. Botoes Imprimir e Voltar.",
    papel: REGENTE,
    rota: (turmas) => {
      const id = turmas.find((t) => t.nome === "4ºB")?.id ?? "";
      return `/turmas/${id}/quadro`;
    },
    acao: async (page) => {
      // M23 (T10): "Boletim" virou um chevron de ação de linha, com aria-label
      // "Ver boletim de <nome>" (web/src/paginas/quadro/textos.ts: boletimDe).
      const botao = page.getByRole("button", { name: /^Ver boletim de /i }).first();
      await botao.waitFor({ timeout: 10000 });
      await botao.click();
      await page.waitForURL(/\/boletim$/, { timeout: 12000 });
      await page.waitForTimeout(500);
    },
    variantes: ["claro-1024"],
  },
  {
    arquivo: "03-painel-alertas",
    titulo: "Painel com alertas pedagógicos",
    descricao:
      "Painel inicial exibindo até 5 alertas com ícone de severidade (vermelho/âmbar/azul) e link de ação. Alerta de objetivo crítico e de frequência em risco.",
    papel: REGENTE,
    rota: naTurma4B("/", "&periodo=1"),
    variantes: ["claro-1024"],
  },
  {
    arquivo: "04-mapa-calor-g3",
    titulo: "G3 — mapa de calor objetivo × aluno",
    descricao:
      "Grade com cor de calor proporcional à taxa de êxito por objetivo: vermelho < 50%, âmbar 50–74%, verde ≥ 75%. Percentual em cada célula.",
    papel: REGENTE,
    rota: naTurma4B("/avaliacao", "&periodo=1"),
    acao: async (page) => {
      await escolherDisciplina(page);
      await abrirAba(page, "Mapa de calor");
    },
    variantes: ["claro-1024"],
  },
  {
    arquivo: "05-cobertura-g6",
    titulo: "G6 — cobertura por disciplina",
    descricao:
      "Barras horizontais mostrando cobertura percentual de cada disciplina no bimestre. Cores seguem a mesma escala do G3.",
    papel: REGENTE,
    rota: naTurma4B("/avaliacao", "&periodo=1"),
    acao: async (page) => {
      await escolherDisciplina(page);
      await abrirAba(page, "Cobertura", "Cobertura por disciplina");
    },
    variantes: ["claro-1024"],
  },
];

const INSTRUTOR = "instrutor@demo.alcance";

const m3b = [
  {
    arquivo: "01-atividades-coordenacao",
    titulo: "Contraturno — Atividades (coordenação)",
    descricao:
      "Lista de atividades com horário, dias e situação. Formulário de cadastro visível para coordenação e administração.",
    papel: COORD,
    rota: "/contraturno/atividades",
  },
  {
    arquivo: "02-atividades-instrutor",
    titulo: "Contraturno — Atividades (instrutor)",
    descricao:
      "O instrutor vê apenas as suas atividades, sem o formulário de cadastro.",
    papel: INSTRUTOR,
    rota: "/contraturno/atividades",
  },
  {
    arquivo: "03-presenca-futebol",
    titulo: "Contraturno — Grade de presença",
    descricao:
      "Grade de presença do encontro, com P/F por aluno e botão Salvar. Apenas P e F — sem FJ (D-32d).",
    papel: INSTRUTOR,
    rota: "/contraturno/atividades",
    acao: async (page) => {
      await page.waitForSelector("table", { timeout: 8000 });
      // Sem o `if (isVisible())` de antes: se o link não existir, a foto tem de
      // falhar, e não sair da lista de atividades fingindo ser a presença.
      const link = page.getByRole("link", { name: /futebol/i }).first();
      await link.waitFor({ timeout: 8000 });
      await link.click();
      await page.waitForSelector('button:has-text("Salvar")', { timeout: 10000 });
      await page.waitForTimeout(400);
    },
    variantes: ["claro-1024", "claro-768"],
  },
  {
    arquivo: "04-matriculas-coordenacao",
    titulo: "Contraturno — Matrículas (coordenação)",
    descricao:
      "Painel de matrículas e inscrições no contraturno. Somente coordenação e administração.",
    papel: COORD,
    rota: "/contraturno/matriculas",
  },
];

const ajuda = [
  {
    arquivo: "01-ajuda-chamada",
    titulo: "Painel de ajuda — tela Chamada",
    descricao:
      "Drawer de ajuda contextual aberto na tela de chamada, exibindo o conteudo do arquivo chamada.md.",
    papel: REGENTE,
    rota: "/chamada",
    acao: async (page) => {
      await page.waitForSelector('button[aria-label="Abrir ajuda"]', { timeout: 8000 });
      await page.click('button[aria-label="Abrir ajuda"]');
      await page.waitForSelector('[role="complementary"]', { timeout: 5000 });
      await page.waitForTimeout(500);
    },
    variantes: ["claro-1024"],
  },
  {
    arquivo: "02-ajuda-objetivos",
    titulo: "Painel de ajuda — tela Objetivos",
    descricao:
      "Drawer de ajuda contextual aberto na tela de objetivos.",
    papel: REGENTE,
    rota: "/objetivos",
    acao: async (page) => {
      await page.waitForSelector('button[aria-label="Abrir ajuda"]', { timeout: 8000 });
      await page.click('button[aria-label="Abrir ajuda"]');
      await page.waitForSelector('[role="complementary"]', { timeout: 5000 });
      await page.waitForTimeout(500);
    },
    variantes: ["claro-1024"],
  },
];

// A turma e o período vêm da URL (?turma=&periodo=); a tela não tem selects
// próprios. Espera os blocos carregarem: o título da evolução, a tabela de
// alunos e o fim dos indicadores de carregamento.
async function aguardarGraficosDoPainel(page) {
  await page.locator("#titulo-evolucao").waitFor({ timeout: 10000 });
  await page.getByRole("region", { name: "Alunos da turma" }).waitFor({ timeout: 10000 });
  await page.getByRole("img", { name: /Evolução (bimestral|por )/ }).waitFor({ timeout: 10000 });
  await page.waitForFunction(() => !document.querySelector('[role="status"]'), { timeout: 10000 });
  await page.waitForTimeout(800);
}

const painel = [
  {
    arquivo: "01-painel-performance-admin",
    titulo: "Painel de Performance — Admin (todas as turmas)",
    descricao:
      "Painel de desempenho pedagógico visto pelo administrador: seletor de turma/bimestre e os 4 gráficos (médias por disciplina, situação dos alunos, evolução bimestral, frequência e cobertura).",
    papel: ADMIN,
    rota: naTurma("4ºB", "/painel-performance", "&periodo=1"),
    acao: aguardarGraficosDoPainel,
    variantes: ["claro-1024", "escuro-1024"],
  },
  {
    arquivo: "02-painel-performance-professor",
    titulo: "Painel de Performance — Professor (sua turma)",
    descricao:
      "Mesmo painel visto por um professor: exibe apenas as turmas do seu vínculo.",
    papel: REGENTE,
    rota: naTurma("4ºB", "/painel-performance", "&periodo=1"),
    acao: aguardarGraficosDoPainel,
    variantes: ["claro-1024"],
  },
];

// ---------- M7b: motor de auditoria (ADR-0018) ----------

async function aguardarMatrizDaAuditoria(page) {
  await page.getByRole("heading", { name: "Auditoria", level: 2 }).waitFor({ timeout: 10000 });
  await page.getByRole("checkbox", { name: /Obrigatório|obrigatório/ }).first().waitFor({ timeout: 10000 });
  await page.waitForTimeout(300);
}

async function abrirPorQueDaMatriz(page) {
  await aguardarMatrizDaAuditoria(page);
  await page.getByRole("button", { name: "Por quê?" }).first().click();
  await page.waitForTimeout(300);
}

async function aguardarListaDaAuditoria(page) {
  await page.getByRole("table", { name: /Registros da auditoria/ }).waitFor({ timeout: 10000 });
  await page.waitForTimeout(300);
}

// Resposta forjada pela própria ferramenta (page.route): o banco de demonstração não é adulterado.
const VERIFICACAO_COM_QUEBRA = {
  verificadaEm: new Date().toISOString(),
  duracaoMs: 380,
  segredoDeDesenvolvimento: false,
  cadeias: [
    {
      cadeia: "permanente",
      situacao: "quebrada",
      verificados: 18233,
      primeiraSequencia: 1,
      ultimaSequencia: 48211,
      integraAte: 18233,
      quebra: {
        sequencia: 18234,
        registroId: "00000000-0000-7000-8000-000000000001",
        ocorridoEm: new Date().toISOString(),
        motivo: "CONTEUDO_ALTERADO",
      },
      ocorrencias: [
        {
          sequencia: 18234,
          registroId: "00000000-0000-7000-8000-000000000001",
          ocorridoEm: new Date().toISOString(),
          motivo: "CONTEUDO_ALTERADO",
        },
        {
          sequencia: 30100,
          registroId: "00000000-0000-7000-8000-000000000002",
          ocorridoEm: new Date().toISOString(),
          motivo: "SEQUENCIA_AUSENTE",
        },
      ],
      totalOcorrencias: 2,
      cortes: [],
      cabeca: { sequencia: 48211, chaveResumo: "9f2c1ab07d3e44f2" },
      pendentesSelagem: 0,
      pendenteMaisAntigo: null,
      selagemAtrasada: false,
      registrosNaParticaoPadrao: 0,
      segredoDiferente: false,
    },
    {
      cadeia: "acesso",
      situacao: "integra",
      verificados: 120,
      primeiraSequencia: 1,
      ultimaSequencia: 120,
      integraAte: 120,
      quebra: null,
      ocorrencias: [],
      totalOcorrencias: 0,
      cortes: [],
      cabeca: { sequencia: 120, chaveResumo: "a41be07c9d2255e1" },
      pendentesSelagem: 0,
      pendenteMaisAntigo: null,
      selagemAtrasada: false,
      registrosNaParticaoPadrao: 0,
      segredoDiferente: false,
    },
  ],
  fila: { pendentes: 0, descartadosDesdePartida: 0 },
};

const m7b = [
  {
    arquivo: "01-admin-auditoria-matriz",
    titulo: "Administração — Auditoria (matriz, administração)",
    descricao:
      "Matriz tela × ação com as células obrigatórias travadas (cadeado e texto \"Obrigatório\") e o motivo de uma delas aberto em \"Por quê?\". A administração edita e salva (D-52).",
    papel: ADMIN,
    rota: "/admin?aba=auditoria",
    acao: abrirPorQueDaMatriz,
  },
  {
    arquivo: "02-admin-auditoria-leitura",
    titulo: "Administração — Auditoria (matriz, coordenação)",
    descricao:
      "A coordenação vê a mesma matriz em modo de leitura: caixas desabilitadas, sem botão de salvar.",
    papel: COORD,
    rota: "/admin?aba=auditoria",
    acao: aguardarMatrizDaAuditoria,
  },
  {
    arquivo: "03-auditoria-registros",
    titulo: "Auditoria — Registros",
    descricao:
      "Consulta com filtros (período, usuário, tela, ação, objeto, aluno, dispositivo), lista paginada, ação em texto e selagem por escrito, e a exportação com aviso.",
    papel: ADMIN,
    rota: "/auditoria",
    acao: aguardarListaDaAuditoria,
  },
  {
    arquivo: "04-auditoria-registros-vazio",
    titulo: "Auditoria — Registros (nenhum resultado)",
    descricao:
      "Um filtro que não encontra nada: mensagem e botão \"Limpar filtros\".",
    papel: ADMIN,
    rota: "/auditoria?objeto=objeto_que_nao_existe",
    acao: async (page) => {
      await page.getByText("Nenhum registro neste período com estes filtros.").waitFor({ timeout: 10000 });
      await page.waitForTimeout(300);
    },
  },
  {
    arquivo: "05-auditoria-detalhe-alteracao",
    titulo: "Auditoria — Detalhe de uma alteração",
    descricao:
      "Registro de uma alteração com o estado antes e depois lado a lado; o campo que mudou leva a marca \"alterado\". Origem (dispositivo, IP, navegador) e dados de integridade.",
    papel: ADMIN,
    rota: "/auditoria?acao=alteracao",
    acao: async (page) => {
      await aguardarListaDaAuditoria(page);
      await page.getByRole("link", { name: /Ver o registro de/ }).first().click();
      await page.getByRole("heading", { name: "Registro da auditoria" }).waitFor({ timeout: 10000 });
      await page.getByRole("columnheader", { name: "Antes" }).waitFor({ timeout: 10000 });
      await page.waitForTimeout(300);
    },
  },
  {
    arquivo: "06-auditoria-integridade-integra",
    titulo: "Auditoria — Integridade (verificada)",
    descricao:
      "Resultado de \"Verificar agora\" no banco de demonstração. Com a chave de desenvolvimento, a situação sai como \"Atenção\", com a explicação de que a verificação não tem valor de prova.",
    papel: ADMIN,
    rota: "/auditoria?aba=integridade",
    acao: async (page) => {
      await page.getByRole("button", { name: "Verificar agora" }).click();
      await page.getByRole("article", { name: "Registros permanentes" }).waitFor({ timeout: 15000 });
      await page.waitForTimeout(300);
    },
  },
  {
    arquivo: "07-auditoria-integridade-quebra",
    titulo: "Auditoria — Integridade (quebra encontrada)",
    descricao:
      "Quebra simulada: a ferramenta intercepta a resposta da verificação (o banco de demonstração não é adulterado). Mostra o ponto de quebra em linguagem de escola, com o link do registro.",
    papel: ADMIN,
    rota: "/auditoria?aba=integridade",
    acao: async (page) => {
      await page.route("**/api/v1/auditoria/verificacao", (rota) =>
        rota.fulfill({ status: 200, contentType: "application/json", body: JSON.stringify(VERIFICACAO_COM_QUEBRA) }),
      );
      await page.getByRole("button", { name: "Verificar agora" }).click();
      await page.getByText("Quebra encontrada").waitFor({ timeout: 15000 });
      await page.waitForTimeout(300);
    },
  },
];

const aguardarPerfil = async (page) => {
  await page.getByLabel("Nota mínima da escala").waitFor({ timeout: 10000 });
  await page.waitForTimeout(300);
};

// O banco de demonstração tem três anos (ferramentas/demo): 2026 (4ºB, modelo Brasil, não muda), 2027
// (6 períodos, escala 1–10 com tabela de faixas, ajuste da nota final, ajuste "1º ciclo" com conceito;
// perfil travado pelas avaliações) e 2028 (modelo Brasil, sem avaliação: perfil livre).
const escolherAnoDoPerfil = (ano) => async (page) => {
  await page.getByLabel("Ano letivo").waitFor({ timeout: 10000 });
  await page.getByLabel("Ano letivo").selectOption({ label: String(ano) });
  await aguardarPerfil(page);
};

const m8 = [
  {
    arquivo: "01-admin-perfil-avaliacao",
    titulo: "Administração — Perfil de avaliação (ano livre, administração)",
    descricao:
      "Aba nova do M8: seletor de ano letivo, faixa de estado, as seções de escala, períodos, aprovação, frequência, critério, expressão e ajuste da nota final. O ano de 2028 ainda não tem avaliação: a estrutura está livre e todos os campos são editáveis.",
    papel: ADMIN,
    rota: "/admin?aba=perfil-avaliacao",
    acao: escolherAnoDoPerfil(2028),
  },
  {
    arquivo: "02-admin-perfil-confirmacao",
    titulo: "Administração — Perfil de avaliação (confirmação de gravação)",
    descricao:
      "Ao gravar, o diálogo mostra o alcance (disciplinas com período aberto e alunos ativos), devolvido pelo servidor, e, com o perfil travado (2027), lembra que só os itens de política mudam.",
    papel: ADMIN,
    rota: "/admin?aba=perfil-avaliacao",
    acao: async (page) => {
      await escolherAnoDoPerfil(2027)(page);
      await page.getByRole("button", { name: "Gravar perfil" }).click();
      await page.getByRole("dialog", { name: "Gravar o perfil de avaliação?" }).waitFor({ timeout: 10000 });
      await page.waitForTimeout(300);
    },
  },
  {
    arquivo: "03-admin-perfil-ajustes-serie",
    titulo: "Administração — Perfil de avaliação (ajustes por série)",
    descricao:
      "Um ajuste por série novo, ainda não gravado, no ano livre (2028): nome e faixa de séries, e cada item como \"Igual ao ano\" ou \"Valor próprio\" (aqui, a nota de aprovação própria). O ajuste \"1º ciclo\" já gravado, com conceitos próprios, aparece no fim da captura 04.",
    papel: ADMIN,
    rota: "/admin?aba=perfil-avaliacao",
    acao: async (page) => {
      await escolherAnoDoPerfil(2028)(page);
      await page.getByRole("button", { name: "Acrescentar ajuste por série" }).click();
      await page.getByLabel("Nome do ajuste").fill("1º ciclo");
      await page.getByLabel("Até o ano").selectOption("3");
      const nota = page.getByRole("group", { name: "Nota de aprovação" });
      await nota.getByRole("radio", { name: "Valor próprio" }).check();
      await nota.getByLabel("Nota mínima para aprovação").fill("5");
      await page.getByRole("heading", { name: /1º ciclo/ }).scrollIntoViewIfNeeded();
      await page.waitForTimeout(300);
    },
  },
  {
    arquivo: "04-admin-perfil-travado",
    titulo: "Administração — Perfil de avaliação (estrutura travada)",
    descricao:
      "O ano de 2027 já tem avaliações lançadas: a faixa de estado informa o travamento e os itens estruturais (escala, conversão, média final, expressão) ficam desabilitados, com o cadeado e o texto \"travado\". Os itens de política (aprovação, ajuste da nota final) continuam editáveis. No fim, o ajuste por série \"1º ciclo\" já gravado.",
    papel: ADMIN,
    rota: "/admin?aba=perfil-avaliacao",
    acao: escolherAnoDoPerfil(2027),
  },
  {
    arquivo: "05-admin-perfil-leitura",
    titulo: "Administração — Perfil de avaliação (coordenação, leitura)",
    descricao:
      "A coordenação vê o perfil de 2027 em modo de leitura: campos desabilitados e sem o botão de gravar.",
    papel: COORD,
    rota: "/admin?aba=perfil-avaliacao",
    acao: escolherAnoDoPerfil(2027),
  },
  {
    arquivo: "06-admin-anos-letivos-novo",
    titulo: "Administração — Anos letivos (novo ano, modelo e períodos)",
    descricao:
      "Novo ano letivo com a escolha do modelo de perfil (só Brasil no M8) e a quantidade de períodos (de 2 a 6, 4 sugeridos), aqui com 5 períodos para 2029.",
    papel: ADMIN,
    rota: "/admin?aba=anos-letivos",
    acao: async (page) => {
      await page.getByRole("button", { name: "Novo ano letivo" }).first().click();
      await page.getByLabel("Modelo de perfil de avaliação").waitFor({ timeout: 10000 });
      await page.getByLabel("Quantidade de períodos").selectOption("5");
      await page.getByLabel("Ano", { exact: true }).fill("2029");
      await page.waitForTimeout(300);
    },
  },
  {
    arquivo: "07-admin-turmas-serie",
    titulo: "Administração — Turmas (série)",
    descricao:
      "A lista ganha a coluna Série (\"Sem série\" em texto quando falta) e o formulário ganha Nível e Ano, aqui com 4º ano do ensino fundamental no 4ºB.",
    papel: ADMIN,
    rota: "/admin?aba=turmas",
    acao: async (page) => {
      // A lista abre no ano mais recente; o 4ºB é de 2026.
      await page.getByLabel("Ano letivo").selectOption({ label: "2026" });
      await page.getByRole("button", { name: "Editar turma 4ºB" }).click();
      await page.getByLabel("Nível").selectOption("fundamental");
      await page.getByLabel("Ano", { exact: true }).selectOption("4");
      await page.waitForTimeout(300);
    },
  },
  {
    arquivo: "08-admin-escola",
    titulo: "Administração — Escola (sem os parâmetros de cálculo)",
    descricao:
      "A tela de Escola corrigida: só nome, CNPJ, endereço e aula extra. Os parâmetros de cálculo agora moram no perfil do ano, com o link para a aba.",
    papel: ADMIN,
    rota: "/admin?aba=escola",
    acao: async (page) => {
      await page.getByLabel("Nome da escola").waitFor({ timeout: 10000 });
      await page.waitForTimeout(300);
    },
  },
  {
    arquivo: "15-admin-perfil-tabela-faixas",
    titulo: "Administração — Perfil de avaliação (tabela de faixas)",
    descricao:
      "No ano livre (2028), a conversão por tabela de faixas aparece com uma linha por faixa (\"a partir de X% → nota Y\"), editável. Com o perfil travado, a escolha fica desabilitada (04).",
    papel: ADMIN,
    rota: "/admin?aba=perfil-avaliacao",
    acao: async (page) => {
      await escolherAnoDoPerfil(2028)(page);
      await page.getByRole("radio", { name: /Tabela de faixas/ }).check();
      await page.getByRole("group", { name: "Faixas de conversão" }).scrollIntoViewIfNeeded();
      await page.waitForTimeout(300);
    },
  },
];

// ---- T15 e T16 (M8): quadro, boletim, grade e painel com o perfil do servidor ----
// O 4ºB (2026) é o modelo Brasil puro e não tem ajuste. O 6ºC de 2027 (Beatriz) tem escala 1–10 com
// tabela de faixas, 6 períodos e o ajuste da nota final limitado; o 2ºC de 2027 é do "1º ciclo" e
// mostra a nota com o conceito.
const rotaQuadroDa = (nome) => (turmas) => {
  const id = turmas.find((t) => t.nome === nome)?.id ?? "";
  return `/turmas/${id}/quadro`;
};

const abrirDialogoDeAjuste = async (page) => {
  const botao = page.getByRole("button", { name: /^Ajustar a nota final de/ }).first();
  await botao.waitFor({ timeout: 12000 });
  await botao.scrollIntoViewIfNeeded();
  await botao.click();
  const dialogo = page.getByRole("dialog", { name: "Ajustar a nota final" });
  await dialogo.waitFor({ timeout: 10000 });
  return dialogo;
};

// Nota no limite alto do intervalo que o servidor mandou ("5,0 a 7,0" → "7,0").
const preencherAjuste = async (dialogo) => {
  const intervalo = await dialogo.locator("dd").nth(1).innerText();
  await dialogo.getByLabel("Nota final ajustada").fill(intervalo.split(" a ")[1] ?? "");
  await dialogo
    .getByLabel("Justificativa")
    .fill("Trajetória de recuperação ao longo do ano, com melhora nas atividades em sala.");
};

const aguardarQuadro = async (page) => {
  await page.getByRole("button", { name: /^Ver boletim de/ }).first().waitFor({ timeout: 12000 });
};

const abrirBoletimDaLinha = async (page, marca) => {
  await aguardarQuadro(page);
  await page
    .getByRole("row")
    .filter({ has: page.getByText(marca, { exact: true }) })
    .getByRole("button", { name: /^Ver boletim de/ })
    .first()
    .click();
  await page.waitForURL(/\/boletim$/, { timeout: 12000 });
};

m8.push(
  {
    arquivo: "09-quadro-medias",
    titulo: "Quadro de médias — 6ºC de 2027 (6 períodos, ajuste da nota final ligado)",
    descricao:
      "Quadro com uma coluna por período do perfil (6) e a nota final de cada disciplina, formatada como o servidor mandou (escala 1–10, sem conta no navegador). Com o ajuste ligado no perfil, cada célula com nota ganha o botão \"Ajustar\" (44 × 44 px), e as notas ajustadas trazem a marca em texto. O resultado fica em texto.",
    papel: PROF_2027,
    rota: rotaQuadroDa("6ºC"),
    acao: async (page) => {
      await page.getByRole("button", { name: /^Ajustar a nota final de/ }).first().waitFor({ timeout: 12000 });
      await page.waitForTimeout(300);
    },
  },
  {
    arquivo: "10-quadro-ajuste-dialogo",
    titulo: "Quadro de médias — diálogo de ajuste da nota final",
    descricao:
      "O diálogo mostra a nota calculada e o intervalo permitido (informados pelo servidor), o campo da nota, a justificativa obrigatória com contador de 500 e, logo abaixo do campo, a orientação de LGPD. O servidor é quem confere o intervalo.",
    papel: PROF_2027,
    rota: rotaQuadroDa("6ºC"),
    acao: async (page) => {
      const dialogo = await abrirDialogoDeAjuste(page);
      await preencherAjuste(dialogo);
      await page.waitForTimeout(300);
    },
  },
  {
    arquivo: "11-quadro-nota-ajustada",
    titulo: "Quadro de médias — nota ajustada pelo professor",
    descricao:
      "A célula mostra a nota final, a marca em texto \"ajustada\" e, no detalhe, a nota calculada, a justificativa e quem ajustou.",
    papel: PROF_2027,
    rota: rotaQuadroDa("6ºC"),
    acao: async (page) => {
      await aguardarQuadro(page);
      await page.getByText("ajustada", { exact: true }).first().click();
      await page.waitForTimeout(300);
    },
  },
  {
    arquivo: "12-boletim-memoria-de-calculo",
    titulo: "Boletim — memória de cálculo com o ajuste do professor",
    descricao:
      "O boletim ganha a nota final, a marca \"ajustada\" e a memória de cálculo: perfil, escala, conversão por tabela com a faixa usada em cada período, critérios, aprovação e, com ajuste, a nota calculada, a ajustada e a justificativa.",
    papel: PROF_2027,
    rota: rotaQuadroDa("6ºC"),
    variantes: ["claro-1024", "escuro-1024"],
    acao: async (page) => {
      await abrirBoletimDaLinha(page, "ajustada");
      await page.getByRole("region", { name: "Memória de cálculo" }).waitFor({ timeout: 10000 });
      await page.getByRole("region", { name: "Memória de cálculo" }).scrollIntoViewIfNeeded();
      await page.waitForTimeout(400);
    },
  },
  {
    arquivo: "13-grade-avaliacao-perfil",
    titulo: "Grade de avaliação — nota ao vivo pelo perfil, com o seletor de 6 períodos",
    descricao:
      "O 6ºC de 2027: a linha de nota da grade usa a escala 1–10 e as casas do perfil que o servidor manda, e o seletor de contexto oferece os 6 períodos do ano.",
    papel: PROF_2027,
    rota: (turmas) => {
      const t = turmas.find((x) => x.nome === "6ºC");
      return `/avaliacao?turma=${t?.id ?? ""}&periodo=1&disciplina=${t?.disciplinas?.[0]?.id ?? ""}`;
    },
    variantes: ["claro-1024"],
    acao: async (page) => {
      await page.getByRole("grid").waitFor({ timeout: 12000 });
      await page.waitForTimeout(300);
    },
  },
  {
    arquivo: "14-painel-performance-aprovacao",
    titulo: "Painel de performance — linha da nota de aprovação do perfil",
    descricao:
      "O 6ºC de 2027: as barras e o gráfico de evolução trazem a linha de referência da nota de aprovação (6,0 na escala 1–10), com o valor em texto, vinda do servidor, e as casas da escala do perfil. O título diz \"período\" porque o ano tem 6.",
    papel: PROF_2027,
    rota: naTurma("6ºC", "/painel-performance", "&periodo=1"),
    variantes: ["claro-1024", "escuro-1024"],
    acao: aguardarGraficosDoPainel,
  },
  {
    arquivo: "16-quadro-conceito",
    titulo: "Quadro de médias — nota e conceito (1º ciclo)",
    descricao:
      "O 2ºC de 2027 usa o ajuste por série \"1º ciclo\": a expressão é nota e conceito, e cada célula mostra o número com o conceito (Em desenvolvimento, Satisfatório, Pleno) que o servidor mandou.",
    papel: PROF_2027,
    rota: rotaQuadroDa("2ºC"),
    acao: async (page) => {
      await aguardarQuadro(page);
      await page.waitForTimeout(300);
    },
  },
  {
    arquivo: "17-boletim-conceito",
    titulo: "Boletim — nota e conceito (1º ciclo)",
    descricao:
      "O boletim de um aluno do 2ºC: a nota final e o conceito, com a nota de aprovação própria do ciclo (5,0) na memória de cálculo.",
    papel: PROF_2027,
    rota: rotaQuadroDa("2ºC"),
    acao: async (page) => {
      await aguardarQuadro(page);
      await page.getByRole("button", { name: /^Ver boletim de/ }).first().click();
      await page.waitForURL(/\/boletim$/, { timeout: 12000 });
      await page.getByRole("region", { name: "Memória de cálculo" }).waitFor({ timeout: 10000 });
      await page.waitForTimeout(400);
    },
  },
  {
    arquivo: "18-quadro-ajuste-a-revisar",
    titulo: "Quadro de médias — ajuste a revisar",
    descricao:
      "Depois que a escola reduziu o limite do ajuste (de 1,0 para 0,5), um ajuste antigo deixou de caber na regra: a célula mostra a marca em texto \"ajuste a revisar\" e o detalhe com a nota calculada, a justificativa e quem ajustou. O ajuste não vale até o professor refazê-lo ou retirá-lo.",
    papel: PROF_2027,
    rota: rotaQuadroDa("6ºC"),
    acao: async (page) => {
      await aguardarQuadro(page);
      await page.getByText("ajuste a revisar", { exact: true }).first().click();
      await page.waitForTimeout(300);
    },
  },
);

// ---- M8b: frequência por disciplina e frequência total ----
// O 7ºA (por disciplina, visto pela coordenação) tem chamada de Língua Portuguesa e Educação Física em parte
// dos dias; o aluno nº 5 fica abaixo de 75% em Educação Física e acima no total (D-72, D-75). O 4ºB (com
// regente) só ganha a coluna "Frequência" do quadro.
const aguardarFrequencia = async (page) => {
  await page.getByRole("columnheader", { name: "Frequência" }).first().waitFor({ timeout: 12000 });
  await page.waitForTimeout(300);
};

const abrirBoletimDoAluno5 = async (page) => {
  await aguardarQuadro(page);
  await page
    .getByRole("row")
    .filter({ has: page.locator(".quadro__numero-aluno", { hasText: /^5$/ }) })
    .getByRole("button", { name: /^Ver boletim de/ })
    .click();
  await page.waitForURL(/\/boletim$/, { timeout: 12000 });
  await page.getByRole("columnheader", { name: "Resultado" }).waitFor({ timeout: 12000 });
  await page.waitForTimeout(300);
};

// O boletim impresso é o HTML do servidor: abre o endereço do aluno nº 5 (o mesmo do botão Imprimir).
const abrirBoletimImpresso = async (page) => {
  await aguardarQuadro(page);
  const turmaId = page.url().match(/\/turmas\/([^/]+)\/quadro/)?.[1] ?? "";
  // O servidor entrega o HTML como anexo (download): busca o texto e o desenha numa página em branco.
  const html = await page.evaluate(async (t) => {
    const q = await (await fetch(`/api/v1/turmas/${t}/medias`)).json();
    const alunoId = q.alunos.find((a) => a.numero === 5)?.id ?? "";
    return await (await fetch(`/api/v1/turmas/${t}/alunos/${alunoId}/boletim.html`)).text();
  }, turmaId);
  await page.goto("about:blank");
  await page.setContent(html);
  await page.waitForTimeout(300);
};

const m8b = [
  {
    arquivo: "01-quadro-7a-frequencia",
    titulo: "Quadro de médias — 7ºA, com a coluna \"Frequência\"",
    descricao:
      "Turma por disciplina. A coluna \"Frequência\" mostra a frequência total anual de cada aluno (todas as aulas do ano), com a dica visível sobre o mínimo do perfil. É a total que decide a reprovação por frequência (D-75). Sem aula, \"—\".",
    papel: COORD,
    rota: rotaQuadroDa("7ºA"),
    acao: aguardarFrequencia,
  },
  {
    arquivo: "02-boletim-7a-por-disciplina",
    titulo: "Boletim — aluno nº 5 do 7ºA",
    descricao:
      "Coluna \"Frequência\" por disciplina (só na turma por disciplina): Educação Física abaixo de 75%, \"—\" nas disciplinas sem aula registrada. No rodapé: a frequência anual total, a frase de que a reprovação considera a total e a legenda do \"—\".",
    papel: COORD,
    rota: rotaQuadroDa("7ºA"),
    acao: abrirBoletimDoAluno5,
  },
  {
    arquivo: "03-boletim-7a-impresso",
    titulo: "Boletim impresso — aluno nº 5 do 7ºA",
    descricao:
      "O HTML do servidor para impressão, com a coluna \"Frequência\", a frase e a legenda do \"—\" no rodapé.",
    papel: COORD,
    rota: rotaQuadroDa("7ºA"),
    acao: abrirBoletimImpresso,
    variantes: ["claro-1024"],
  },
  {
    arquivo: "04-quadro-4b",
    titulo: "Quadro de médias — 4ºB (com regente)",
    descricao:
      "O 4ºB só ganha a coluna \"Frequência\" (a total); o restante do quadro fica como antes.",
    papel: REGENTE,
    rota: rotaQuadroDa("4ºB"),
    acao: aguardarFrequencia,
  },
  {
    arquivo: "05-boletim-4b",
    titulo: "Boletim — aluno do 4ºB (com regente)",
    descricao:
      "Sem a coluna \"Frequência\" por disciplina, sem a frase e sem a legenda: o boletim fica igual, linha a linha.",
    papel: REGENTE,
    rota: rotaQuadroDa("4ºB"),
    acao: async (page) => {
      await aguardarQuadro(page);
      await page.getByRole("button", { name: /^Ver boletim de/ }).first().click();
      await page.waitForURL(/\/boletim$/, { timeout: 12000 });
      await page.getByRole("columnheader", { name: "Resultado" }).waitFor({ timeout: 12000 });
      await page.waitForTimeout(300);
    },
  },
  {
    arquivo: "06-painel-alertas",
    titulo: "Painel inicial — alertas em ordem de risco (4ºB)",
    descricao:
      "Os alertas de frequência em risco vêm do servidor na ordem de risco (D-74): do mais próximo da reprovação para o menos. A frequência é a total do período.",
    papel: REGENTE,
    rota: naTurma4B("/", "&periodo=1"),
    acao: async (page) => {
      await page.getByRole("list", { name: "Lista de alertas" }).waitFor({ timeout: 12000 });
      await page.waitForTimeout(300);
    },
  },
];

// ---- M9a: avaliação por prova (notas e mista) ----
// O 8ºA (2026, turma por disciplina, modelo Brasil): Matemática por notas nos quatro bimestres (1º ao 3º
// fechados, 4º aberto, com ausência, dispensa, pendente e um instrumento ainda sem nota); Língua Portuguesa
// por objetivos no 1º e por notas depois; Ciências mista (0,4 / 0,6) no 3º (fechado) e no 4º (aberto, com
// um aluno sem objetivo avaliado: composição reduzida); História e Geografia por objetivos; Arte, Educação
// Física e Língua Inglesa ainda sem lançamento (a modalidade pode mudar). No 6ºC de 2027 (escala 1–10 com
// tabela), o 3º período de Língua Portuguesa é por notas, para a faixa usada.
const rotaDoOitavo = (caminho, disciplina, periodo) => (turmas) => {
  const t = turmas.find((x) => x.nome === "8ºA");
  const d = t?.disciplinas?.find((x) => x.nome === disciplina);
  return `${caminho}?turma=${t?.id ?? ""}&periodo=${periodo}&disciplina=${d?.id ?? ""}`;
};

const rotaModalidadeDo8A = (disciplina) => (turmas) => {
  const t = turmas.find((x) => x.nome === "8ºA");
  const d = t?.disciplinas?.find((x) => x.nome === disciplina);
  return `/turmas/${t?.id ?? ""}/modalidade?turma=${t?.id ?? ""}&disciplina=${d?.id ?? ""}`;
};

const aguardarGradeDeNotas = async (page) => {
  await page.locator(".nota-celula").first().waitFor({ timeout: 12000 });
  await page.waitForTimeout(400);
};

const aguardarModalidades = async (page) => {
  await page.getByText("Período 4", { exact: true }).first().waitFor({ timeout: 12000 });
  await page.waitForTimeout(300);
};

const aguardarInstrumentos = async (page) => {
  await page.getByRole("list", { name: "Instrumentos do período" }).waitFor({ timeout: 12000 });
  await page.waitForTimeout(300);
};

const m9 = [
  {
    arquivo: "01-modalidade-periodos-travados",
    titulo: "Modalidade de avaliação — Matemática do 8ºA (períodos travados)",
    descricao:
      "Os quatro períodos de Matemática são \"Por notas\". Os três primeiros estão fechados (\"Fechado\") e o quarto já tem lançamento (\"Já tem lançamento: a modalidade não muda\"): o seletor fica desabilitado, e o motivo aparece em texto, não só no cadeado. O aviso \"A modalidade só muda enquanto o período não tem nenhum lançamento\" fica visível.",
    papel: COORD,
    rota: rotaModalidadeDo8A("Matemática"),
    acao: aguardarModalidades,
  },
  {
    arquivo: "02-modalidade-mista-pesos",
    titulo: "Modalidade de avaliação — Ciências do 8ºA (mista, pesos 0,4 e 0,6)",
    descricao:
      "Ciências é por objetivos nos dois primeiros períodos e mista no 3º (fechado) e no 4º (com lançamento). Na mista, os dois pesos aparecem com a soma conferida em texto (\"soma 1,00\").",
    papel: COORD,
    rota: rotaModalidadeDo8A("Ciências"),
    acao: aguardarModalidades,
  },
  {
    arquivo: "03-modalidade-periodo-livre",
    titulo: "Modalidade de avaliação — Arte do 8ºA (períodos livres, escolhendo a mista)",
    descricao:
      "Arte ainda não tem lançamento: o seletor está habilitado (\"Pode mudar\"). Aqui, o 1º período foi trocado para a mista, e os campos de peso apareceram com a soma em texto. Nada foi gravado.",
    papel: ADMIN,
    rota: rotaModalidadeDo8A("Arte"),
    acao: async (page) => {
      await aguardarModalidades(page);
      await page.getByLabel("Modalidade do período 1").selectOption("mista");
      await page.getByLabel("Peso dos objetivos, período 1").fill("0,4");
      await page.getByLabel("Peso das notas, período 1").fill("0,6");
      await page.waitForTimeout(300);
    },
  },
  {
    arquivo: "04-instrumentos-lista",
    titulo: "Instrumentos — Matemática do 8ºA, 4º bimestre (aberto)",
    descricao:
      "Os instrumentos em ordem de data, com referência, tipo, data, \"peso 2 · vale 10\", a política de ausência (\"ausência fica fora\" ou \"ausência vale zero\") e os totais (\"lançadas · ausentes · pendentes\"). O último instrumento ainda não tem nenhuma nota e diz que não entra no cálculo. Há os botões Novo instrumento e Copiar.",
    papel: PROF_7A,
    rota: rotaDoOitavo("/instrumentos", "Matemática", 4),
    acao: aguardarInstrumentos,
  },
  {
    arquivo: "05-instrumentos-novo",
    titulo: "Instrumentos — formulário de novo instrumento",
    descricao:
      "O formulário com tipo, referência, descrição, data (com o intervalo do período), peso, valor máximo (já com o máximo da escala do perfil) e a política de ausência em dois botões de rádio com explicação.",
    papel: PROF_7A,
    rota: rotaDoOitavo("/instrumentos", "Matemática", 4),
    acao: async (page) => {
      await aguardarInstrumentos(page);
      // O fundo do diálogo cobre só a altura da janela: uma janela alta mostra o formulário inteiro.
      await page.setViewportSize({ width: page.viewportSize().width, height: 1250 });
      await page.getByRole("button", { name: "Novo instrumento" }).first().click();
      await page.getByLabel("Descrição").waitFor({ timeout: 10000 });
      await page.waitForTimeout(300);
    },
  },
  {
    arquivo: "06-instrumentos-copia",
    titulo: "Instrumentos — copiar de outra turma ou período",
    descricao:
      "O diálogo de cópia com a origem escolhida (8ºA, Matemática, período 2) e a prévia da lista que será copiada. As notas não são copiadas.",
    papel: PROF_7A,
    rota: rotaDoOitavo("/instrumentos", "Matemática", 4),
    acao: async (page) => {
      await aguardarInstrumentos(page);
      await page.getByRole("button", { name: "Copiar de outra turma ou período" }).click();
      await page.getByLabel("Turma de origem").selectOption({ label: "8ºA" });
      await page.getByLabel("Disciplina de origem").selectOption({ label: "Matemática" });
      await page.getByLabel("Período de origem").selectOption({ label: "Período 2" });
      await page.getByRole("region", { name: "Instrumentos que serão copiados" }).getByRole("listitem").first().waitFor({ timeout: 10000 });
      await page.waitForTimeout(300);
    },
  },
  {
    arquivo: "07-instrumentos-fechado",
    titulo: "Instrumentos — período fechado (Matemática, 1º bimestre)",
    descricao:
      "Período fechado: a lista fica em leitura, com o aviso \"Fechado em DD/MM/AAAA\", sem os botões de criar, editar ou desativar.",
    papel: PROF_7A,
    rota: rotaDoOitavo("/instrumentos", "Matemática", 1),
    acao: aguardarInstrumentos,
  },
  {
    arquivo: "08-instrumentos-periodo-por-objetivos",
    titulo: "Instrumentos — período por objetivos (História, 4º bimestre)",
    descricao:
      "História é por objetivos: a tela avisa que não há instrumentos para cadastrar e não oferece o botão de criar; o caminho é a Modalidade de avaliação.",
    papel: COORD,
    rota: rotaDoOitavo("/instrumentos", "História", 4),
    acao: async (page) => {
      await page.getByText(/avaliado por objetivos/).first().waitFor({ timeout: 12000 });
      await page.waitForTimeout(300);
    },
  },
  {
    arquivo: "09-notas-grade-aberta",
    titulo: "Notas — Matemática do 8ºA, 4º bimestre (aberto)",
    descricao:
      "Grade aluno × instrumento: alunos nas linhas, instrumentos nas colunas, cabeçalhos fixos. As células trazem a nota digitável, \"Aus.\" (ausente), \"Disp.\" (dispensado) e vazio (pendente). O último instrumento diz \"ainda sem nota: não entra no cálculo\". A coluna final traz a média do período como o servidor a devolveu e a última linha, a média da turma por instrumento. Abaixo, o painel de encerramento com a pendência de nota.",
    papel: PROF_7A,
    rota: rotaDoOitavo("/notas", "Matemática", 4),
    acao: aguardarGradeDeNotas,
  },
  {
    arquivo: "10-notas-acima-do-maximo",
    titulo: "Notas — nota acima do máximo recusada",
    descricao:
      "Digitar 11 numa prova que vale 10: a célula fica com a borda de erro e a mensagem \"Máximo 10,0\" abaixo do campo. O valor não é enviado.",
    papel: PROF_7A,
    rota: rotaDoOitavo("/notas", "Matemática", 4),
    acao: async (page) => {
      await aguardarGradeDeNotas(page);
      const campo = page.getByLabel(/^Hugo Meireles Dória, P8: pendente/);
      await campo.scrollIntoViewIfNeeded();
      await campo.fill("11");
      await campo.press("Enter");
      await page.getByText("Máximo 10,0").first().waitFor({ timeout: 8000 });
      await page.waitForTimeout(300);
    },
  },
  {
    arquivo: "11-notas-menu-ausencia",
    titulo: "Notas — menu da célula (ausente, dispensar, limpar)",
    descricao:
      "O menu da célula pendente oferece \"Ausente\", \"Dispensar (não estava na turma)\" e \"Limpar\", com a legenda da dispensa. A dispensa não tem atalho de teclado, para não ser marcada por engano.",
    papel: PROF_7A,
    rota: rotaDoOitavo("/notas", "Matemática", 4),
    acao: async (page) => {
      await aguardarGradeDeNotas(page);
      await page.getByRole("button", { name: /^Mais opções de Hugo Meireles Dória em P8/ }).click();
      await page.getByRole("button", { name: /^Dispensar/ }).first().waitFor({ timeout: 8000 });
      await page.waitForTimeout(300);
    },
  },
  {
    arquivo: "12-notas-mista-composicao-reduzida",
    titulo: "Notas — Ciências do 8ºA, 4º bimestre (mista, composição reduzida)",
    descricao:
      "Período misto (0,4 objetivos / 0,6 notas). A média traz as duas parcelas; o aluno sem nenhum objetivo avaliado (Josué) mostra \"composição reduzida: só notas\". Os objetivos se avaliam na grade de objetivos.",
    papel: ADMIN,
    rota: rotaDoOitavo("/notas", "Ciências", 4),
    acao: aguardarGradeDeNotas,
  },
  {
    arquivo: "13-notas-memoria-de-calculo",
    titulo: "Notas — memória de cálculo (aluna com ausência que vale zero)",
    descricao:
      "A memória do 1º bimestre de Matemática para a aluna ausente na prova bimestral (política \"vale zero\"): instrumento a instrumento, a nota e o máximo, o percentual, o peso, se entra na média e por quê, o percentual do período, a conversão e a nota.",
    papel: PROF_7A,
    rota: rotaDoOitavo("/notas", "Matemática", 1),
    acao: async (page) => {
      await aguardarGradeDeNotas(page);
      await page.setViewportSize({ width: page.viewportSize().width, height: 1250 });
      await page.getByRole("button", { name: /^Ver como a média de Cíntia Aguiar Leme foi calculada/ }).click();
      await page.getByRole("dialog").waitFor({ timeout: 8000 });
      await page.waitForTimeout(400);
    },
  },
  {
    arquivo: "14-notas-memoria-faixa",
    titulo: "Notas — memória de cálculo com a faixa da tabela (6ºC de 2027)",
    descricao:
      "No perfil 1–10 com tabela de faixas, a memória diz qual faixa da tabela de conversão foi usada. O 3º período de Língua Portuguesa do 6ºC é por notas.",
    papel: PROF_2027,
    rota: (turmas) => {
      const t = turmas.find((x) => x.nome === "6ºC");
      const d = t?.disciplinas?.find((x) => x.nome === "Língua Portuguesa");
      return `/notas?turma=${t?.id ?? ""}&periodo=3&disciplina=${d?.id ?? ""}`;
    },
    variantes: ["claro-1024", "escuro-1024"],
    acao: async (page) => {
      await aguardarGradeDeNotas(page);
      await page.setViewportSize({ width: page.viewportSize().width, height: 1250 });
      await page.getByRole("button", { name: /^Ver como a média de .* foi calculada/ }).first().click();
      await page.getByRole("dialog").waitFor({ timeout: 8000 });
      await page.waitForTimeout(400);
    },
  },
  {
    arquivo: "15-notas-fechamento-pendencia",
    titulo: "Notas — encerrar período com pendência de nota",
    descricao:
      "O painel de encerramento do 4º bimestre de Matemática lista a pendência por instrumento (a prova bimestral) e o aviso do instrumento sem nenhuma nota. Ao marcar o aluno como ausente numa prova com política \"vale zero\", o painel pede confirmação com o texto \"Nesta prova a ausência vale zero\". Nada foi gravado.",
    papel: PROF_7A,
    rota: rotaDoOitavo("/notas", "Matemática", 4),
    acao: async (page) => {
      await aguardarGradeDeNotas(page);
      await page.getByRole("button", { name: /^Marcar Hugo Meireles Dória como ausente em P8/ }).click();
      await page.getByText(/Nesta prova a ausência vale zero/).first().waitFor({ timeout: 8000 });
      await page.waitForTimeout(300);
    },
  },
  {
    arquivo: "16-notas-periodo-fechado",
    titulo: "Notas — período fechado (Matemática, 1º bimestre)",
    descricao:
      "Grade em leitura, com \"Fechado em DD/MM/AAAA por Nome\" e a média congelada destacada com o texto \"congelada\".",
    papel: PROF_7A,
    rota: rotaDoOitavo("/notas", "Matemática", 1),
    acao: async (page) => {
      await aguardarGradeDeNotas(page);
      await page.getByText(/Fechado em/).first().waitFor({ timeout: 8000 });
    },
  },
  {
    arquivo: "17-avaliacao-objetivos-periodo-por-notas",
    titulo: "Grade de objetivos num período por notas (aviso)",
    descricao:
      "Matemática do 4º bimestre é por notas: a tela de objetivos não mostra grade e avisa que o período é avaliado por notas, com o caminho para as notas.",
    papel: PROF_7A,
    rota: rotaDoOitavo("/avaliacao", "Matemática", 4),
    acao: async (page) => {
      await page.getByText(/avaliado por notas/).first().waitFor({ timeout: 12000 });
      await page.waitForTimeout(300);
    },
  },
  {
    arquivo: "18-quadro-8a",
    titulo: "Quadro de médias — 8ºA (períodos por notas)",
    descricao:
      "O quadro do 8ºA com a nota do período de cada disciplina, como o servidor a calculou (Matemática e Língua Portuguesa por notas, Ciências mista, as demais por objetivos). Disciplina sem nota é \"—\".",
    papel: COORD,
    rota: rotaQuadroDa("8ºA"),
    variantes: ["claro-1024", "escuro-1024"],
    acao: async (page) => {
      // Janela larga: todas as disciplinas cabem sem rolagem lateral.
      await page.setViewportSize({ width: 1700, height: 900 });
      await aguardarQuadro(page);
      await page.waitForTimeout(300);
    },
  },
  {
    arquivo: "18b-quadro-8a-detalhe",
    titulo: "Quadro de médias — detalhe de uma célula por notas e da mista",
    descricao:
      "O detalhe da nota final mostra, por período, a modalidade e a cobertura certa para ela (instrumentos avaliados, nunca \"0 de 0 objetivos\"), as duas parcelas na mista e a composição reduzida.",
    papel: COORD,
    rota: rotaQuadroDa("8ºA"),
    variantes: ["claro-1024"],
    acao: async (page) => {
      await page.setViewportSize({ width: 1700, height: 1300 });
      await aguardarQuadro(page);
      await page.getByRole("button", { name: "Ver o detalhe de Josué Prado Linhares em Ciências" }).click();
      await page.getByRole("dialog").waitFor({ timeout: 8000 });
      await page.waitForTimeout(300);
    },
  },
  {
    arquivo: "19-boletim-8a",
    titulo: "Boletim — aluna do 8ºA (tela)",
    descricao:
      "O boletim de um aluno do 8ºA com a nota de cada disciplina e a memória de cálculo, que ganha a modalidade de cada período e, nos períodos por notas, a tabela de instrumentos.",
    papel: COORD,
    rota: rotaQuadroDa("8ºA"),
    acao: async (page) => {
      await aguardarQuadro(page);
      await page.getByRole("button", { name: /^Ver boletim de/ }).first().click();
      await page.waitForURL(/\/boletim$/, { timeout: 12000 });
      await page.getByRole("region", { name: "Memória de cálculo" }).waitFor({ timeout: 10000 });
      await page.getByRole("region", { name: "Memória de cálculo" }).scrollIntoViewIfNeeded();
      await page.waitForTimeout(400);
    },
  },
  {
    arquivo: "20-boletim-8a-impresso",
    titulo: "Boletim impresso — aluno nº 5 do 8ºA",
    descricao:
      "O HTML do servidor para impressão, com o bloco dos instrumentos dos períodos por notas.",
    papel: COORD,
    rota: rotaQuadroDa("8ºA"),
    acao: abrirBoletimImpresso,
    variantes: ["claro-1024"],
  },
  {
    arquivo: "21-admin-perfil-modalidades",
    titulo: "Administração — Perfil de avaliação, seção Modalidades (2026)",
    descricao:
      "A seção \"Modalidades de avaliação\" do perfil de 2026: as modalidades permitidas, a padrão (travada depois da primeira avaliação) e os pesos padrão da mista.",
    papel: ADMIN,
    rota: "/admin?aba=perfil-avaliacao",
    acao: async (page) => {
      await escolherAnoDoPerfil(2026)(page);
      const secao = page.getByText("Modalidades permitidas neste ano").first();
      await secao.waitFor({ timeout: 10000 });
      await secao.scrollIntoViewIfNeeded();
      await page.waitForTimeout(300);
    },
  },
];

export const catalogo = { m0, m1, m2, m3, m4, m5, m3b, ajuda, painel, m7b, m8, m8b, m9 };
