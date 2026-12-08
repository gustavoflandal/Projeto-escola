// Gera web/src/estilos/tokens.css a partir de docs/design/tokens.json (H-009).
// Uso: npm run tokens. O CSS gerado é versionado; não o edite à mão.
import { readFileSync, writeFileSync, mkdirSync } from 'node:fs';
import { dirname, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const aqui = dirname(fileURLToPath(import.meta.url));
const origem = resolve(aqui, '../../docs/design/tokens.json');
const destino = resolve(aqui, '../src/estilos/tokens.css');

const tokens = JSON.parse(readFileSync(origem, 'utf8'));

function exigir(condicao, mensagem) {
  if (!condicao) {
    console.error(`gerar-tokens: ${mensagem}`);
    process.exit(1);
  }
}

exigir(tokens.cor && typeof tokens.cor === 'object', 'campo "cor" ausente em tokens.json');

const linhasClaro = [];
const linhasEscuro = [];

// Cores (variam por tema)
for (const [nome, valor] of Object.entries(tokens.cor)) {
  exigir(valor.claro && valor.escuro, `cor "${nome}" sem valor claro/escuro`);
  linhasClaro.push(`  --${nome}: ${valor.claro};`);
  linhasEscuro.push(`  --${nome}: ${valor.escuro};`);
}

// Sombras (variam por tema)
for (const [nome, valor] of Object.entries(tokens.sombra ?? {})) {
  linhasClaro.push(`  --${nome}: ${valor.claro};`);
  linhasEscuro.push(`  --${nome}: ${valor.escuro};`);
}

// Tokens independentes do tema
const comuns = [];
const opacidade = tokens['estado-opacidade-fundo'];
exigir(typeof opacidade === 'number', '"estado-opacidade-fundo" ausente');
comuns.push(`  --estado-opacidade-fundo: ${Math.round(opacidade * 100)}%;`);

for (const [nome, valor] of Object.entries(tokens.fonte ?? {})) {
  comuns.push(`  --fonte-${nome}: ${valor};`);
}

for (const [nome, t] of Object.entries(tokens.tipografia ?? {})) {
  const familia = tokens.fonte?.[t.familia];
  exigir(familia, `tipografia "${nome}" usa família desconhecida "${t.familia}"`);
  comuns.push(`  --fonte-${nome}-familia: var(--fonte-${t.familia});`);
  comuns.push(`  --fonte-${nome}-tamanho: ${t.tamanho};`);
  comuns.push(`  --fonte-${nome}-entrelinha: ${t.entrelinha};`);
  comuns.push(`  --fonte-${nome}-peso: ${t.peso};`);
}

for (const [nome, valor] of Object.entries(tokens.espaco ?? {})) {
  comuns.push(`  --${nome}: ${valor};`);
}

for (const [nome, valor] of Object.entries(tokens.raio ?? {})) {
  comuns.push(`  --${nome}: ${valor};`);
}

for (const [nome, valor] of Object.entries(tokens.movimento ?? {})) {
  comuns.push(`  --${nome}: ${valor};`);
}

exigir(tokens['alvo-toque-minimo'], '"alvo-toque-minimo" ausente');
comuns.push(`  --alvo-toque-minimo: ${tokens['alvo-toque-minimo']};`);

const css = `/*
 * ARQUIVO GERADO por web/scripts/gerar-tokens.mjs a partir de docs/design/tokens.json.
 * Não edite à mão: altere tokens.json e rode "npm run tokens".
 */

:root {
  color-scheme: light;
${comuns.join('\n')}

  /* Tema claro (padrão) */
${linhasClaro.join('\n')}
}

:root[data-tema="escuro"] {
  color-scheme: dark;
${linhasEscuro.join('\n')}
}

@media (prefers-color-scheme: dark) {
  :root:not([data-tema="claro"]) {
    color-scheme: dark;
${linhasEscuro.map((l) => '  ' + l).join('\n')}
  }
}
`;

mkdirSync(dirname(destino), { recursive: true });
writeFileSync(destino, css, 'utf8');
console.log(`gerar-tokens: ${destino} atualizado.`);
