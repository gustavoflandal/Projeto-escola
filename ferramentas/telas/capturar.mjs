// Gera as capturas de tela versionadas para validação visual sem executar o
// sistema (docs/qualidade/definicao-de-pronto.md). Dois modos, ambos gravando em
// docs/telas/<marco>/ (tema claro, escuro e tablet, conforme o catálogo):
//
//   npm run capturar -- m1            as telas de um marco
//   npm run capturar -- --todos       todos os marcos de uma vez, ao fim de cada
//                                     fase (um banco recriado, um servidor)
//
// Antes, em ambos: cd web && npm run build
//
// Passos: recria o banco alcance_demo com dados fictícios (ferramentas/demo),
// sobe o binário Go servindo web/dist na porta 8091, entra com cada papel e
// fotografa as telas do catálogo (telas.mjs). Usa o Microsoft Edge instalado
// (canal msedge) via playwright-core.
import { spawn, spawnSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import { existsSync, mkdirSync, readdirSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';
import { chromium } from 'playwright-core';
import { catalogo, SENHA_DEMO } from './telas.mjs';

const aqui = dirname(fileURLToPath(import.meta.url));
const raiz = resolve(aqui, '../..');
// Ordem dos marcos em --todos. O m0 já está dentro do m1.
const MARCOS_TODOS = ['m1', 'm2', 'm3', 'm3b', 'm4', 'm5', 'ajuda', 'painel', 'm7b', 'm8', 'm8b', 'm9'];

const args = process.argv.slice(2);
const todos = args.includes('--todos');
const marcoUnico = todos ? null : (args[0] ?? 'm1');
if (marcoUnico && !catalogo[marcoUnico]) {
  console.error(`Marco desconhecido: ${marcoUnico}. Disponíveis: ${Object.keys(catalogo).join(', ')} ou --todos`);
  process.exit(1);
}
const marcos = todos ? MARCOS_TODOS : [marcoUnico];

const PORTA = 8091;
const BASE = `http://localhost:${PORTA}`;
const BANCO_DEMO = 'postgres://alcance:alcance@localhost:5450/alcance_demo?sslmode=disable';
const saidaDe = (m) => join(raiz, 'docs', 'telas', m);

// Lista de fotos a tirar: { tela, variante, marco, arquivo }.
const fotos = marcos.flatMap((m) =>
  catalogo[m].flatMap((tela) =>
    (tela.variantes ?? ['claro-1024', 'escuro-1024', 'claro-768']).map((variante) => ({
      tela,
      variante,
      marco: m,
      arquivo: `${tela.arquivo}--${variante}.png`,
    })),
  ),
);
const env = {
  ...process.env,
  GOTOOLCHAIN: 'local',
  ALCANCE_AMBIENTE: 'desenvolvimento',
  ALCANCE_BANCO_URL: BANCO_DEMO,
  ALCANCE_PORTA: String(PORTA),
  ALCANCE_WEB_DIR: join(raiz, 'web', 'dist'),
  ALCANCE_URL_PUBLICA: BASE,
};

function passo(msg) {
  console.log(`\n▸ ${msg}`);
}

function executar(cmd, args) {
  const r = spawnSync(cmd, args, { cwd: raiz, env, stdio: 'inherit', shell: process.platform === 'win32' });
  if (r.status !== 0) throw new Error(`${cmd} ${args.join(' ')} falhou (${r.status})`);
}

async function esperarSaude(tentativas = 60) {
  for (let i = 0; i < tentativas; i++) {
    try {
      const r = await fetch(`${BASE}/saude`);
      if (r.ok) return;
    } catch {
      /* ainda subindo */
    }
    await new Promise((ok) => setTimeout(ok, 500));
  }
  throw new Error('o servidor não respondeu em /saude');
}

async function principal() {
  if (!existsSync(join(raiz, 'web', 'dist', 'index.html'))) {
    throw new Error('web/dist não existe: rode "cd web && npm run build" antes.');
  }

  passo('Recriando o banco de demonstração (dados fictícios)');
  executar('go', ['run', './ferramentas/demo']);

  passo('Compilando e subindo o servidor na porta ' + PORTA);
  const binario = join('bin', process.platform === 'win32' ? 'servidor-telas.exe' : 'servidor-telas');
  executar('go', ['build', '-o', binario, './cmd/servidor']);
  const servidor = spawn(join(raiz, binario), [], { cwd: raiz, env, stdio: 'ignore' });
  try {
    await esperarSaude();

    for (const m of marcos) {
      rmSync(saidaDe(m), { recursive: true, force: true });
      mkdirSync(saidaDe(m), { recursive: true });
    }

    passo(`Capturando ${fotos.length} fotos de ${marcos.map((m) => m.toUpperCase()).join(', ')}`);
    const navegador = await chromium.launch({ channel: 'msedge', headless: true });
    const indice = [];
    const erros = [];
    const falhas = [];
    // Uma sessão por papel, reaproveitada em todas as fotos: o servidor limita
    // logins a 20 por minuto por IP (ADR-0010).
    const sessoes = new Map();
    async function sessaoDe(papel) {
      if (!sessoes.has(papel)) {
        const ctx = await navegador.newContext();
        const r = await ctx.request.post(`${BASE}/api/v1/sessao`, { data: { email: papel, senha: SENHA_DEMO } });
        if (!r.ok()) throw new Error(`login de ${papel} falhou: ${r.status()}`);
        const turmas = (await (await ctx.request.get(`${BASE}/api/v1/eu`)).json()).turmas ?? [];
        sessoes.set(papel, { estado: await ctx.storageState(), turmas });
        await ctx.close();
      }
      return sessoes.get(papel);
    }
    for (const foto of fotos) {
      const { tela, variante } = foto;
      {
        const [tema, largura] = variante.split('-');
        const viewport = largura === '768' ? { width: 768, height: 1024 } : { width: 1024, height: 768 };
        const sessao = tela.papel ? await sessaoDe(tela.papel) : null;
        const ctx = await navegador.newContext({
          viewport,
          colorScheme: tema === 'escuro' ? 'dark' : 'light',
          locale: 'pt-BR',
          storageState: sessao?.estado,
        });
        const page = await ctx.newPage();
        page.on('pageerror', (e) => erros.push(`${tela.arquivo}/${variante}: ${e.message}`));
        const turmas = sessao?.turmas ?? [];
        const rota = typeof tela.rota === 'function' ? tela.rota(turmas) : tela.rota;
        await page.goto(BASE + rota, { waitUntil: 'networkidle' });
        if (tela.acao) {
          try {
            await tela.acao(page);
          } catch (e) {
            // Sem a interação, a foto sairia da tela de base — e uma tela errada
            // na documentação é pior do que uma tela faltando, porque o
            // responsável valida o visual por ela sem executar o sistema.
            falhas.push(`${tela.arquivo}/${variante}: ${e.message.split('\n')[0]}`);
            await ctx.close();
            continue;
          }
        }
        // Volta ao topo: na foto da página inteira, o cabeçalho fixo seria desenhado na posição da rolagem.
        await page.evaluate(() => window.scrollTo(0, 0));
        await page.waitForTimeout(300);
        // `fullPage: true` fotografa além da viewport, mas o layout continua medido contra a
        // viewport original (1024×768 ou 768×1024): quem gruda no RODAPÉ (position: sticky;
        // bottom: 0, caso só do total da chamada) sai desenhado no meio da página, na marca
        // dos 768 px, em vez de depois da última linha — sem efeito real ao rolar, só na foto
        // estática. Diálogos nativos (`showModal`) centralizam pela viewport de verdade, então
        // não têm esse problema e não podem ganhar o mesmo tratamento (ficariam fora do lugar
        // numa viewport maior). Por isso o contorno é só para quem tem `.chamada__rodape`:
        // redimensiona a viewport para a altura real do conteúdo e tira uma foto comum, onde o
        // "sticky" já nasce no fim, sem nada para colar.
        const temRodapeChamada = await page.evaluate(() => !!document.querySelector('.chamada__rodape'));
        if (temRodapeChamada) {
          const altura = await page.evaluate(() => document.documentElement.scrollHeight);
          const largura = page.viewportSize()?.width ?? 1024;
          await page.setViewportSize({ width: largura, height: altura });
          await page.waitForTimeout(150);
          await page.screenshot({ path: join(saidaDe(foto.marco), foto.arquivo) });
        } else {
          await page.screenshot({ path: join(saidaDe(foto.marco), foto.arquivo), fullPage: true });
        }
        indice.push({ tela, variante, arquivo: foto.arquivo, marco: foto.marco });
        console.log(`  ✓ ${foto.marco}/${foto.arquivo}`);
        await ctx.close();
      }
    }
    await navegador.close();
    for (const m of marcos) escreverIndice(indice.filter((i) => i.marco === m), m);

    console.log(`
${indice.length} capturas em ${marcos.map((m) => `docs/telas/${m}/`).join(', ')}`);

    if (falhas.length) {
      console.error(`\n✗ ${falhas.length} tela(s) sem foto: a interação antes da captura falhou.`);
      console.error('  Nenhuma imagem foi gravada para elas — corrija o seletor em telas.mjs.');
      for (const f of falhas) console.error(`    ${f}`);
    }

    // Pares idênticos valem por marco: o mesmo caminho em marcos distintos é legítimo.
    const repetidas = marcos.flatMap((m) => capturasRepetidas(saidaDe(m)).map((g) => g.map((a) => `${m}/${a}`)));
    if (repetidas.length) {
      console.error('\n✗ Capturas idênticas byte a byte: pelo menos uma mostra a tela errada,');
      console.error('  porque a interação que deveria mudar a tela não aconteceu.');
      for (const grupo of repetidas) console.error(`    ${grupo.join('  ==  ')}`);
    }

    if (erros.length) {
      console.error('\n✗ Erros de JavaScript nas páginas:');
      for (const e of erros) console.error(`    ${e}`);
    }

    if (falhas.length || repetidas.length || erros.length) process.exitCode = 1;
  } finally {
    servidor.kill();
  }
}

// Duas capturas iguais byte a byte significam que pelo menos uma mostra a tela
// errada: é a assinatura de uma interação que não aconteceu — um clique pulado
// porque o seletor não casou com nada deixa a tela de base intacta. Um locator
// que não encontra elemento nenhum responde `false` a isVisible() sem lançar
// erro, então essa checagem é a única que pega o caso.
function capturasRepetidas(pasta) {
  const porConteudo = new Map();
  const pngs = readdirSync(pasta, { recursive: true }).map(String).filter((a) => a.endsWith('.png'));
  for (const arquivo of pngs) {
    const chave = createHash('sha1').update(readFileSync(join(pasta, arquivo))).digest('hex');
    if (!porConteudo.has(chave)) porConteudo.set(chave, []);
    porConteudo.get(chave).push(arquivo);
  }
  return [...porConteudo.values()].filter((grupo) => grupo.length > 1).map((g) => g.sort());
}

function escreverIndice(indice, marco) {
  const saida = saidaDe(marco);
  const nomes = { 'claro-1024': 'Tema claro, 1024 × 768', 'escuro-1024': 'Tema escuro, 1024 × 768', 'claro-768': 'Tablet em retrato, 768 × 1024' };
  let md = `# Telas — marco ${marco.toUpperCase()}\n\n`;
  md += '> Geradas automaticamente por `ferramentas/telas` com **dados fictícios** do banco de demonstração. ';
  md += `Para regenerar: \`cd web && npm run build && cd ../ferramentas/telas && npm run capturar -- ${marco}\`.\n\n`;
  const porTela = new Map();
  for (const item of indice) {
    if (!porTela.has(item.tela)) porTela.set(item.tela, []);
    porTela.get(item.tela).push(item);
  }
  for (const [tela, itens] of porTela) {
    md += `## ${tela.titulo}\n\n${tela.descricao}\n\n`;
    if (tela.papel) md += `Visto como: \`${tela.papel}\`.\n\n`;
    for (const item of itens) md += `**${nomes[item.variante] ?? item.variante}**\n\n![${tela.titulo} — ${item.variante}](${item.arquivo})\n\n`;
  }
  writeFileSync(join(saida, 'README.md'), md);
  // Índice geral das telas de todos os marcos.
  const marcos = readdirSync(join(raiz, 'docs', 'telas'), { withFileTypes: true }).filter((d) => d.isDirectory()).map((d) => d.name).sort();
  let geral = '# Telas do sistema\n\n';
  geral += 'Capturas geradas automaticamente a cada marco, com dados fictícios, para validar as telas sem executar o sistema.\n\n';
  geral += '| Marco | Telas |\n| --- | --- |\n';
  for (const m of marcos) geral += `| ${m.toUpperCase()} | [${m}/README.md](${m}/README.md) |\n`;
  writeFileSync(join(raiz, 'docs', 'telas', 'README.md'), geral);
}

principal().catch((e) => {
  console.error('\nFalha:', e.message);
  process.exit(1);
});
