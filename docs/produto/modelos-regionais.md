# Modelos de perfil de avaliação: Paraguai e Argentina

> Derivado de: ADR-0017, D-40
> Data: 2026-11-13 · Autor: especialista em metodologia regional · Situação: **proposta, a confirmar com as escolas**

Este documento propõe os valores iniciais dos modelos **Paraguai** e **Argentina** do perfil de avaliação ([ADR-0017](../arquitetura/adr/0017-perfil-regional-de-avaliacao.md), [D-40](decisoes-pendentes.md#d-40--brasil-e-mercosul-idioma-e-regras-configuráveis-)). O modelo **Brasil** é o comportamento atual e não muda.

Os modelos entram no sistema marcados **"a confirmar"**. A escola só começa a usar o Alcance depois de responder ao questionário do seu país:
- [questionario-regras-paraguai.md](questionario-regras-paraguai.md);
- [questionario-regras-argentina.md](questionario-regras-argentina.md).

## Como ler as tabelas

| Certeza | Significado |
| --- | --- |
| **Confirmado na norma** | O texto oficial (lei ou resolução) foi lido e diz isso |
| **Provável** | Há norma oficial identificada (número e ano), mas o texto integral não pôde ser lido. O conteúdo vem de um resumo oficial do governo ou de um trecho do documento oficial no índice de busca, e a imprensa confirma |
| **A confirmar** | Não há fonte oficial lida. O valor é uma proposta de partida, ou vem só de imprensa ou de site não oficial, que servem apenas como pista |

**Limitações da pesquisa (2026-11-13):**
- O servidor do MEC do Paraguai (`mec.gov.py`) recusou a conexão durante toda a consulta. As resoluções do MEC foram localizadas pelo índice de busca, mas não lidas.
- Vários PDFs oficiais argentinos são digitalizados ou comprimidos, e a ferramenta de consulta não extraiu o texto deles: o anexo da Res. CFE 174/12, o anexo da Res. 2765/MEDGC/24 (CABA) e as Res. 1057/14 e 197/16 (Província de Buenos Aires).
- Nenhuma afirmação abaixo é conhecimento geral apresentado como norma. Onde não houve fonte, o item está "a confirmar".

---

## 1. Paraguai

### Contexto normativo

- A **Educación Escolar Básica (EEB)** tem nove grados, é obrigatória e se divide em três ciclos, segundo a Ley 1264/98 General de Educación, arts. 32 e 34 ([BACN](https://www.bacn.gov.py/leyes-paraguayas/3766/ley-n-1264-general-de-educacion), consulta em 2026-11-13). O art. 35 diz que a avaliação do terceiro ciclo é "contínua e integradora".
- Cabe ao MEC "evaluar el proceso de enseñanza-aprendizaje" (Ley 5749/2017, Carta Orgánica del MEC, art. 5, alínea n; [BACN](https://www.bacn.gov.py/leyes-paraguayas/5260/ley-n-5749-establece-la-carta-organica-del-ministerio-de-educacion-y-ciencias), consulta em 2026-11-13). As regras de avaliação são, portanto, **nacionais** (resoluções do MEC), e não por departamento.
- A faixa de 6 a 14 anos corresponde à EEB, do 1º ao 9º grado. Nenhum item abaixo trata da Educación Media.
- Normas do MEC localizadas, mas não lidas:

  | Norma | O que trata | Como foi localizada |
  | --- | --- | --- |
  | **Resolución 1525** (2013, segundo a imprensa) | Escala de 1 a 5 com informe descritivo; avaliação somativa em três períodos: *ordinario*, *complementario* e *regularización*; duas etapas no ano | Citada por ABC Color, [2020-08-25](https://www.abc.com.py/edicion-impresa/suplementos/escolar/2020/08/25/sistema-de-evaluacion-28/), e Última Hora, [2014-05-26](https://www.ultimahora.com/el-mec-cambia-el-sistema-evaluacion-escolar-basica-n798193) |
  | **Resolución 146/2022** | "Nivel de exigencia", percentual de capacidades avaliadas e distribuição de percentuais para a promoção | Página no MEC: [mec.gov.py/cms_v2/resoluciones/416411-146-2022-zarate2](https://mec.gov.py/cms_v2/resoluciones/416411-146-2022-zarate2), conexão recusada |
  | **Guia MEC "Evaluación del aprendizaje"** | Construção da escala: amplitude = (LS − LI + 1) ÷ 4, em que LS é o total de pontos e LI o limite para a nota 2, dado pelo nível de exigência (70, 80, 90 ou 100%) | Página no MEC: [evaluacion-del-aprendizaje5.htm](https://www.mec.gov.py/cmsmec/wp-content/uploads/2009/05/evaluacion-del-aprendizaje5.htm), de 2009, lida só pelo trecho no índice de busca |
  | **Resolución 602/2020** | Orientações de avaliação da pandemia | Agência IP, [2020-07-23](https://www.ip.gov.py/ip/2020/07/23/mec-oficializa-criterios-generales-del-sistema-de-evaluacion-de-todos-los-niveles-educativos-acordado-durante-el-aty-guasu/). Medida temporária, presumivelmente sem vigência |

- **Nível de exigência (pista).** Segundo a imprensa, a exigência para a nota 2 na EEB caiu de 70% para 60% em 2020 (ABC Color, [2020-07-09](https://www.abc.com.py/edicion-impresa/locales/2020/07/09/no-habra-promedio-final-y-bajan-escala-de-exigencias/)), e era de 60% em 2021 (Última Hora, [2021-05-31](https://www.ultimahora.com/mec-plantea-evaluacion-cuantitativa-y-dar-mas-porcentaje-las-tareas-n2943664)). Não há fonte oficial lida sobre o valor vigente em 2027.

### Tabela do modelo Paraguai

| Item | Valor proposto | Fonte (link e data de consulta) | Certeza | Varia por departamento ou escola? | Opção do perfil que atende |
| --- | --- | --- | --- | --- | --- |
| Escala mínima | 1 | Res. MEC 1525, via ABC Color [2020-08-25](https://www.abc.com.py/edicion-impresa/suplementos/escolar/2020/08/25/sistema-de-evaluacion-28/); guia MEC [evaluacion-del-aprendizaje5.htm](https://www.mec.gov.py/cmsmec/wp-content/uploads/2009/05/evaluacion-del-aprendizaje5.htm). Consulta em 2026-11-13 | Provável | Não (nacional) | `escala.minima = 1` |
| Escala máxima | 5 | Idem | Provável | Não (nacional) | `escala.maxima = 5` |
| Casas decimais | 0 (nota inteira) | Guia MEC (faixas de pontos para as notas inteiras de 2 a 5). Consulta em 2026-11-13 | Provável | Não | `escala.casas = 0` |
| Conversão | `tabela`, com exigência de **60%**: 1 = [0%, 60%); 2 = [60%, 70%); 3 = [70%, 80%); 4 = [80%, 90%); 5 = [90%, 100%] | Guia MEC (fórmula LS/LI, de 2009). O valor de 60% vem só da imprensa: ABC [2020-07-09](https://www.abc.com.py/edicion-impresa/locales/2020/07/09/no-habra-promedio-final-y-bajan-escala-de-exigencias/), Última Hora [2021-05-31](https://www.ultimahora.com/mec-plantea-evaluacion-cuantitativa-y-dar-mas-porcentaje-las-tareas-n2943664) | **A confirmar.** A forma por faixas é provável; o valor de 60% e os limites, não | **Sim**: o nível de exigência (60%, 70% ou outro) e a regra de faixas podem variar por escola e por disciplina | `tabela` atende **em parte**. O MEC monta as faixas sobre **pontos inteiros do total**, e não sobre percentual fixo. Ver lacuna [L1](#l1--faixas-calculadas-sobre-pontos-inteiros-do-total-paraguai) |
| Quantidade de períodos | 2 | Res. MEC 1525/13, via Última Hora [2014-05-26](https://www.ultimahora.com/el-mec-cambia-el-sistema-evaluacion-escolar-basica-n798193): "dos etapas evaluativas", de fevereiro a junho e de julho a novembro | Provável | Não (calendário nacional do MEC) | `periodos = 2` |
| Nome do período | "etapa" / "etapas" | Idem | Provável | Não | Nome do período no perfil |
| Peso dos períodos | 1 e 1 | Não encontrada | A confirmar | Talvez | `peso` por período |
| Média final | `simples` | Não encontrada. A ABC (2020-08-25) diz apenas que a avaliação não se confunde "con la sumatoria de puntos" | **A confirmar** | Talvez | `simples`. Se a regra real for somar os pontos do ano e converter uma vez, nenhuma opção atende: ver lacuna [L2](#l2--média-final-sobre-o-percentual-acumulado-paraguai-a-confirmar) |
| Critério da média anual (ADR-0009) | `nota_arredondada`, na prática igual a `nota_exata` | Sem norma: conceito interno do Alcance. Com conversão por tabela, a nota do período já é inteira, e os dois critérios coincidem | A confirmar | Escola | `criterio_media_anual` |
| Critério do denominador (ADR-0009) | `cadastrados` (padrão do Alcance) | Sem norma: conceito interno do Alcance | A confirmar | Escola | `criterio_denominador` |
| Nota de aprovação | 2 | Guia MEC (o limite LI define a nota 2); imprensa (ABC 2020-07-09: "calificación 2 (dos)") | Provável | Não | `nota_aprovacao = 2` |
| Frequência mínima | **Sem valor no modelo** | Nenhuma fonte encontrada | **A confirmar** | Talvez | `frequencia_minima` |
| Falta justificada conta como falta? | Sim (como no Brasil, D-05) | Nenhuma fonte encontrada | A confirmar | Talvez | Opção "falta justificada conta" |
| Recuperação | `exame_final` | Res. MEC 1525 (períodos *complementario* e *regularización*), via ABC 2020-08-25 | Provável quanto à existência. **Quando, quem faz e como fica a nota estão a confirmar** | Não (nacional) | `exame_final` atende **se** a nota do exame substituir a final e a aprovação no exame for a mesma (2) |
| Oportunidades de exame | 1 ou 2 (*complementario* e *regularización* ou *extraordinario*) | Os nomes vêm da Res. 1525 via imprensa. Segundo o parecer do `especialista-metodologia-regional` (2026-11-20): o nome da oportunidade **varia por grado**; o calendário de 2025 põe as duas em **fevereiro** (Res. MEC 1963/2024); e em 2026-01-09 o MEC anunciou levar o exame para **dezembro** | A confirmar (quantidade, nomes e meses) | Talvez por grado | `exame_oportunidades = 1` ou `2`. O nome por oportunidade não tem opção: lacuna [L7](#l7--aprovação-própria-no-exame-e-disciplina-pendente-para-o-ano-seguinte). A data do exame não tem limite no fim, e ele pode cair no ano civil seguinte (contrato do M9, 3.10) |
| Modalidades permitidas | `notas` e `mista`; `objetivos` também permitida | Guia MEC (pontos de prova escrita, prova prática e trabalhos); imprensa 2020–2021 (indicadores "logrado / no logrado" em 2020; portfólio de evidências com 50–60% do peso em 2021) | A confirmar | Escola | `modalidades` |
| Pesos da mista | 0,5 / 0,5 (padrão do Alcance) | Pista: portfólio com 50% a 60% do peso (Última Hora, 2021-05-31) | A confirmar | Escola | Pesos da mista |
| Tipos de instrumento | *prueba escrita*, *prueba práctica*, *trabajo individual*, *trabajo grupal*, *portafolio* | Guia MEC (2009); Última Hora 2021-05-31 | A confirmar | Escola | Tipos de instrumento |
| Peso do instrumento | **Peso igual à pontuação máxima** (soma de pontos) | Guia MEC: o LS é a soma dos pontos de prova escrita, prova prática e trabalhos | Provável | Escola | Atende com a RN-11 se o professor puser `peso = valor máximo`. Ver a observação na lacuna [L1](#l1--faixas-calculadas-sobre-pontos-inteiros-do-total-paraguai) |
| Documento do aluno | *Cédula de Identidad* (CI) | Nenhuma norma consultada | A confirmar (formato e validação também) | Não | Tipo de documento `CI` |
| Nome da série | "grado" (1.º a 9.º grado) | Ley 1264/98, art. 32 ("nueve grados"), [BACN](https://www.bacn.gov.py/leyes-paraguayas/3766/ley-n-1264-general-de-educacion), 2026-11-13 | **Confirmado na norma** | Não | Nome da série |
| Idioma e local | `es` / `es-PY` | ADR-0017 | Decidido (D-40) | Não | Idioma |
| Informe descritivo junto da nota final | Exigido junto com a planilha numérica final | Res. 1525, via ABC 2020-08-25 | Provável | Não | **Nenhuma** (fora do cálculo). Ver lacuna [L10](#l10--informe-descritivo-e-períodos-intermediários-qualitativos-paraguai) |

---

## 2. Argentina

### O que é nacional e o que é da jurisdição

| Nível | Norma | O que define | Certeza |
| --- | --- | --- | --- |
| **Nacional** | Ley 26.206 de Educación Nacional, art. 16 ([texto atualizado](https://www.argentina.gob.ar/normativa/nacional/123542/actualizacion), 2026-11-13) | Obrigatoriedade escolar dos 4 anos até o fim do secundário | Confirmado na norma |
| **Nacional** | Ley 26.206, art. 26 | Primária obrigatória, "unidad pedagógica y organizativa", a partir dos 6 anos | Confirmado na norma |
| **Nacional** | Ley 26.206, art. 134 | **Cada jurisdição escolhe** primária de 6 anos e secundário de 6, ou primária de 7 e secundário de 5. A faixa de 12 a 14 anos pode ser 7.º grado (primária) ou 1.º/2.º año (secundário), conforme a província | Confirmado na norma |
| **Nacional (federal)** | Res. CFE 174/12, de 2012-06-13 ([Boletín Oficial CABA](https://boletinoficial.buenosaires.gob.ar/normativaba/norma/232661); [cópia na DGCyE](https://abc.gob.ar/secretarias/sites/default/files/2024-12/RES_CGE_17412.pdf)) | **1.º e 2.º grado formam unidade pedagógica**, sem reprovação entre eles; "promoción acompañada"; os regimes de promoção são reformulados a partir de 2013. As jurisdições devem adaptar suas normas | Provável (texto do anexo não lido; confirmado indiretamente pela Res. 2765/MEDGC/24 de CABA e pela Res. 81/13 da DGCyE) |
| **Nacional (federal)** | Res. CFE 93/09, de 2009-12-17 | Orientações para que as jurisdições escrevam o **regime acadêmico do secundário** | Provável |
| **Jurisdição** | Regime acadêmico de cada província e de CABA | **Escala** (conceitual ou numérica), **nota de aprovação**, **períodos** (bimestre, trimestre ou cuatrimestre), **média final**, **intensificação** (dezembro e fevereiro/março), **frequência**, nome da série ("grado" ou "año") | Varia, ver abaixo |

**Conclusão: só a estrutura e a unidade pedagógica são nacionais.** Todos os itens de cálculo do perfil são da jurisdição e, dentro dela, às vezes do ciclo.

### Jurisdições consultadas

| Jurisdição | Norma (primária) | Escala | Aprovação | Períodos | Recuperação | Fonte e certeza |
| --- | --- | --- | --- | --- | --- | --- |
| **CABA** | Res. 2765/MEDGC/24, de 2024-12-20, vigente desde 2025; vale para escolas estatais e privadas supervisionadas | "Escala de progreso" de 5 níveis: *No alcanzó*, *En proceso*, *Alcanzado*, *Avanzado*, *Destacado*. **1.º ciclo só conceitual; 2.º ciclo conceitual e numérica juntas.** Equivalência (trecho do anexo no índice de busca): Destacado = 10, Avanzado = 8/9, En proceso = 4/5 | 1.º a 6.º grado: acredita com "En proceso" ou mais (trecho do anexo; a imprensa diverge). 7.º grado: 6 (só imprensa) | Não identificado | *Acompañamiento para la Promoción*, depois *Promoción Acompañada*. **Repetência só por "No alcanzó" em Lengua e Matemática, do 2.º ao 7.º grado** | [Boletín Oficial](https://boletinoficial.buenosaires.gob.ar/normativaba/norma/770898) e [nota oficial do GCBA](https://buenosaires.gob.ar/gcaba_historico/noticias/nuevo-regimen-academico-para-el-nivel-primario-una-herramienta-para), 2026-11-13. Vigência e alcance: confirmados na norma. Escala e promoção: provável. Números da escala: provável |
| **Província de Buenos Aires** | Res. DGCyE 1057/14 (2014-07-07), alterada pela 197/16 (2016-05-06), **suspensas** pela Res. Conjunta 1872/2020 (pandemia); a retomada não foi confirmada | 1.º ciclo conceitual (*Desaprobado, Regular, Bueno, Muy Bueno, Sobresaliente*); 2.º ciclo numérica de 1 a 10 | **7** no 2.º ciclo | Não identificado | Não identificado | [normas.gba.gob.ar 1057/14](https://normas.gba.gob.ar/ar-b/resolucion/2014/1057/203015) e [197/16](https://normas.gba.gob.ar/ar-b/resolucion/2016/197/201689), 2026-11-13 (metadados lidos). A escala vem de um documento de implementação da DGCyE (2016) lido só pelo índice de busca. **A confirmar**, pela vigência incerta |
| Província de Buenos Aires, secundário | Res. Conjunta 1650/2024 (vigente desde 2025; deroga a 587/11); há uma Res. Conjunta 1884/2025 posterior, com relação ainda não confirmada | Não lida | Não lida | Não lido | Intensificação em dezembro (pista) | [normas.gba.gob.ar 1650/24](https://normas.gba.gob.ar/ar-b/resolucion-conjunta/2024/1650/440121), 2026-11-13. A confirmar |
| **Mendoza** | Res. 1949/DGE/2022 | Numérica de 1 a 10 | **7** nos "espacios curriculares promocionales" | **2** períodos | Intensificação em dezembro e em fevereiro/março. 1.º e 2.º grado em unidade pedagógica. Nota final por "ponderación docente" | [Nota oficial da DGE](https://www.mendoza.gov.ar/prensa/la-dge-establecio-un-nuevo-regimen-de-calificacion-acreditacion-y-promocion-para-el-nivel-primario/), de 2022-05-24, consulta em 2026-11-13. Provável |
| **Misiones** | Normas do CGE e do SPEPM (privadas), resoluções 76/22 e 132/22 | Numérica de 1 a 10, que "continúa vigente" (nota do SPEPM de 2022, link hoje fora do ar) | Não identificada | Cuatrimestres na primária (só imprensa) | Não identificada | A confirmar |

### Jurisdição mais provável e escolha do modelo inicial

Não há evidência que indique a província da primeira escola. Os dois candidatos naturais apontam em direções diferentes:
- **Província de Buenos Aires:** maior sistema escolar do país, mas com a norma da primária suspensa desde 2020 e retomada incerta.
- **Misiones ou Corrientes:** fronteira com o Brasil e o Paraguai, mas com norma não localizada em texto oficial legível.

Por isso, **o modelo Argentina não adota uma jurisdição**. Ele usa o **padrão mais frequente nas jurisdições consultadas** e marca **"a confirmar" em todos os itens jurisdicionais**:
- escala numérica de 1 a 10 (PBA no 2.º ciclo, CABA no 2.º ciclo, Mendoza e Misiones);
- aprovação 7 (PBA e Mendoza);
- intensificação em duas oportunidades (Mendoza e CABA).

A primeira pergunta do questionário argentino é a **província** e a **norma** que a escola segue. A resposta substitui o modelo inteiro.

### Tabela do modelo Argentina

| Item | Valor proposto | Fonte (link e data de consulta) | Certeza | Varia por província ou escola? | Opção do perfil que atende |
| --- | --- | --- | --- | --- | --- |
| Escala mínima | 1 | Mendoza Res. 1949/DGE/22 ([nota DGE](https://www.mendoza.gov.ar/prensa/la-dge-establecio-un-nuevo-regimen-de-calificacion-acreditacion-y-promocion-para-el-nivel-primario/)); PBA Res. 1057/14 e 197/16 (2.º ciclo); CABA Res. 2765/24 (2.º ciclo). Consulta em 2026-11-13 | A confirmar | **Província** e **ciclo**: o 1.º ciclo é conceitual em CABA e na PBA | `escala.minima = 1` |
| Escala máxima | 10 | Idem | A confirmar | Província e ciclo | `escala.maxima = 10` |
| Casas decimais | 0 | Nenhuma fonte lida. As escalas encontradas listam só valores inteiros | A confirmar | Província (alguns secundários usam decimais) | `escala.casas = 0` |
| Conversão | `tabela` com 10 faixas, equivalente a "nota = percentual × 10, meia unidade para cima, com piso 1": 1 = [0%, 15%); 2 = [15%, 25%); 3 = [25%, 35%); 4 = [35%, 45%); 5 = [45%, 55%); 6 = [55%, 65%); 7 = [65%, 75%); 8 = [75%, 85%); 9 = [85%, 95%); 10 = [95%, 100%] | Sem norma: as normas não falam em percentual de objetivos. A proposta preserva a nota de uma prova corrigida de 1 a 10 (4/10 → 4) | A confirmar | Escola | `tabela`. A opção `proporcional` (1 + % × 9) **não serve**: transforma 4/10 em 4,6, que arredonda para 5. Ver lacuna [L3](#l3--proporcional-com-piso-na-mínima-argentina) |
| Rótulo conceitual por faixa | 1.º ciclo e, em CABA, também o 2.º: conceito, e não número (ex.: 8 → "Avanzado") | CABA Res. 2765/24; PBA Res. 1057/14 e 197/16 | Provável (CABA), a confirmar (PBA) | Província e ciclo | **Nenhuma.** Ver lacunas [L4](#l4--escala-conceitual-rótulo-por-faixa-argentina) e [L5](#l5--regra-diferente-por-ciclo-ou-grado-no-mesmo-ano-letivo-argentina-e-paraguai) |
| Quantidade de períodos | 3 | Mendoza usa 2; Misiones, cuatrimestres (só imprensa). Nenhuma fonte oficial lida para 3 | **A confirmar** | **Província** | `periodos` (de 2 a 6) atende qualquer resposta |
| Nome do período | "trimestre" / "trimestres" | Idem | A confirmar | Província ("bimestre", "trimestre", "cuatrimestre", "período") | Nome do período |
| Peso dos períodos | 1, 1 e 1 | Nenhuma fonte | A confirmar | Província | `peso` |
| Média final | `simples` | Nenhuma fonte lida. Mendoza: nota final por "ponderación docente" | **A confirmar** | Província | `simples` ou `ponderada` (a opção `ultimo_periodo` saiu pela D-59). O juízo docente não é atendido: ver lacuna [L9](#l9--nota-final-por-juízo-global-do-docente-argentina-mendoza) |
| Critério da média anual (ADR-0009) | `nota_arredondada` (com tabela, igual a `nota_exata`) | Sem norma: conceito interno do Alcance | A confirmar | Escola | `criterio_media_anual` |
| Critério do denominador (ADR-0009) | `cadastrados` | Sem norma: conceito interno do Alcance | A confirmar | Escola | `criterio_denominador` |
| Nota de aprovação | 7 | PBA Res. 1057/14 e 197/16 (2.º ciclo, vigência incerta); Mendoza Res. 1949/DGE/22. **Diverge** de CABA (4/5 "En proceso" do 1.º ao 6.º; 6 no 7.º grado) | A confirmar | **Província e grado** | `nota_aprovacao`. Uma nota diferente por grado não é atendida: ver [L5](#l5--regra-diferente-por-ciclo-ou-grado-no-mesmo-ano-letivo-argentina-e-paraguai) |
| Frequência mínima | **Sem valor no modelo** | Nenhuma fonte lida para a primária. O secundário costuma contar faltas em número (pista: "más de 25 inasistencias", CABA) | **A confirmar** | Província e nível | `frequencia_minima` (percentual). Limite em número de faltas: ver lacuna [L8](#l8--frequência-por-número-de-faltas-e-fração-de-falta-argentina) |
| Falta justificada conta como falta? | Sim | Nenhuma fonte | A confirmar | Província | Opção "falta justificada conta" |
| Recuperação | `exame_final` (intensificação ou acompanhamento depois do último período) | Mendoza: intensificação em dezembro, fevereiro ou março; CABA: *Acompañamiento para la Promoción* | Provável quanto à existência; a forma de nota está a confirmar | Província | `exame_final`, **se** a nota da instância substituir a final e a aprovação for a mesma. Ver lacuna [L7](#l7--aprovação-própria-no-exame-e-disciplina-pendente-para-o-ano-seguinte) |
| Oportunidades | 2 (dezembro e fevereiro/março) | Mendoza Res. 1949/DGE/22 (nota da DGE) | Provável (Mendoza), a confirmar (demais) | Província | `oportunidades = 2` |
| Unidade pedagógica (1.º e 2.º grado sem reprovação) | 1.º grado sem retenção | Res. CFE 174/12; CABA Res. 2765/24; Mendoza Res. 1949/DGE/22 | **Provável, nacional** | Não | **Nenhuma.** Ver lacuna [L6](#l6--grado-sem-retenção-e-promoção-por-conjunto-de-disciplinas) |
| Promoção do grado | Por conjunto de áreas (CABA: só reprova com "No alcanzó" em Lengua e Matemática) | CABA Res. 2765/24 (nota oficial do GCBA) | Provável (CABA) | Província | **Nenhuma.** Ver [L6](#l6--grado-sem-retenção-e-promoção-por-conjunto-de-disciplinas) |
| Modalidades permitidas | `notas`, `objetivos` e `mista` | Sem norma: decisão da escola | A confirmar | Escola | `modalidades` |
| Pesos da mista | 0,5 / 0,5 | Sem norma | A confirmar | Escola | Pesos da mista |
| Tipos de instrumento | *prueba escrita*, *trabajo práctico*, *exposición oral*, *evaluación integradora* | Mendoza (avaliação integradora no 2.º período); os demais são proposta | A confirmar | Escola | Tipos de instrumento |
| Documento do aluno | DNI (*Documento Nacional de Identidad*) | Nenhuma norma consultada | A confirmar (formato e validação também) | Não | Tipo de documento `DNI` |
| Nome da série | "grado" (1.º a 6.º ou 7.º grado); no secundário, "año" | Ley 26.206, art. 134 (6 ou 7 anos de primária, conforme a jurisdição); CABA usa "grado"; a DGCyE da PBA usa "año" também na primária ("primer año del Primer Ciclo") | Estrutura: confirmada na norma. Nome: a confirmar | **Província** | Nome da série |
| Idioma e local | `es` / `es-AR` | ADR-0017 | Decidido (D-40) | Não | Idioma |

---

## 3. Lacunas das opções do perfil

Regras reais, ou prováveis, que **nenhuma opção atual** do perfil cobre. Nenhuma delas pede fórmula livre (rejeitada na ADR-0017). Cada uma propõe uma **opção fechada** nova e vai para o `arquiteto` (desenho e contrato do M8 ou M11) e para o `guardiao-calculo` (fórmula e testes).

| # | Lacuna | País | Gravidade |
| --- | --- | --- | --- |
| L1 | Faixas calculadas sobre pontos inteiros do total | PY | Alta, se confirmada: muda notas na borda |
| L2 | Média final sobre o percentual acumulado | PY | Média, se a regra existir |
| L3 | Proporcional com piso na mínima | AR (e qualquer escala que não comece em 0) | Baixa, porque a tabela contorna com 0 casas |
| L4 | Escala conceitual (rótulo por faixa) | AR | Alta: o boletim de CABA é conceitual |
| L5 | Regra diferente por ciclo ou grado no mesmo ano | AR, PY | Alta: o perfil é por ano letivo, não por série |
| L6 | Grado sem retenção e promoção por conjunto de disciplinas | AR (nacional), PY (pista) | Alta: o resultado final hoje seria "Reprovado" |
| L7 | Aprovação própria no exame e disciplina pendente | AR, PY | Média; a aprovação própria saiu pela D-98 c; restam o nome das oportunidades e a pendência (M9c) |
| L8 | Frequência por número de faltas e fração de falta | AR | Média, maior no secundário |
| L9 | Nota final por juízo do docente | AR (Mendoza) | Conflita com a regra inegociável 1 |
| L10 | Informe descritivo e períodos intermediários qualitativos | PY | Média, fora do cálculo |
| L12 | Regras de recuperação e exame fora do M9b (D-98) | AR, PY, BR | Média; M11 |
| L13 | Combinar percentuais ou notas na escala de faixas | AR, PY | Alta na borda da aprovação; a confirmar por escola |

### L1 · Faixas calculadas sobre pontos inteiros do total (Paraguai)

- **Regra provável:**
  - O guia do MEC monta a escala sobre os **pontos** da etapa.
  - LS é o total de pontos, e LI é o mínimo para a nota 2, igual à exigência × LS.
  - A amplitude de cada nota de 2 a 5 é (LS − LI + 1) ÷ 4, em **pontos inteiros**, com uma regra própria para distribuir o resto.
  - Abaixo de LI, a nota é 1.
- **Por que a `tabela` atual não basta:** a tabela do perfil tem limites fixos em percentual. Na regra do MEC, o limite depende do total de pontos e do arredondamento de LI.
- **Exemplo:** total de 46 pontos e exigência de 70%. LI = 32,2.
  - Se LI for arredondado para 32, um aluno com 32 pontos (32/46 = 69,57%) recebe **2** pelo MEC.
  - A tabela fixa (2 a partir de 70%) dá **1**.
  - A amplitude é (46 − 32 + 1) ÷ 4 = 3,75 pontos, e a distribuição dos 3 pontos de resto entre as notas também não está definida.
- **Opção nova sugerida:** conversão `faixas_por_pontos`, com estes parâmetros:
  - exigência (%);
  - quantidade de faixas acima da mínima (4);
  - arredondamento de LI: para baixo, para cima ou meia unidade;
  - distribuição do resto: notas mais baixas primeiro ou mais altas primeiro.

  O cálculo usa os pontos obtidos e o total do período, que a RN-11 já conhece quando `peso = valor máximo`.
- **Observação:** a regra do MEC soma pontos, o que equivale à RN-11 com `peso = valor máximo` em cada instrumento. Para evitar erro de digitação, sugerimos a opção de perfil "peso do instrumento = pontuação máxima" (`peso_igual_ao_maximo`).
- **A confirmar:** o guia é de 2009. Num exemplo dele, LI aparece calculado só sobre as "competencias básicas": 70% de 30 pontos básicos = 21, num total de 50. As perguntas P3 e P4 do questionário paraguaio tratam disso.

### L2 · Média final sobre o percentual acumulado (Paraguai, a confirmar)

- **Regra possível:** a nota final é a conversão dos pontos somados do ano, e não a média das notas das etapas.
- **Exemplo:** etapa 1 com 65% (nota 2) e etapa 2 com 92% (nota 5).
  - Média simples das notas: 3,5, que arredonda para **4**.
  - Conversão do percentual acumulado: (65 + 92) ÷ 2 = 78,5%, que dá **3** na tabela de 60%.
- **Opção nova sugerida:** média final `percentual_acumulado`, que faz a média, ou a soma de pontos, na etapa 1 do cálculo e converte uma vez só. Ela só entra se a escola confirmar a regra (pergunta P7 do questionário paraguaio).

### L3 · Proporcional com piso na mínima (Argentina)

- **Regra:** na escala de 1 a 10, uma prova corrigida 4/10 vale 4. A opção `proporcional` (mín + % × (máx − mín)) dá 1 + 0,4 × 9 = 4,6, que arredonda para **5**.
- **Contorno atual:** com 0 casas, a `tabela` de 10 faixas da seção 2 reproduz exatamente "nota = % × 10, meia unidade para cima, com piso 1".
- **Opção nova sugerida:** conversão `proporcional_com_piso`, em que nota = max(mín, % × máx). Ela só é necessária se alguma escola usar casas decimais. Exemplo: 4,5/10 com 1 casa dá 4,5, e não 5,1.

### L4 · Escala conceitual, ou rótulo por faixa (Argentina)

- **Regra provável:** em CABA (Res. 2765/24), o boletim do 1.º ciclo traz só o conceito (*No alcanzó*, *En proceso*, *Alcanzado*, *Avanzado*, *Destacado*), e o 2.º ciclo traz o conceito e o número. Na PBA (1057/14), o 1.º ciclo é conceitual (*Desaprobado* a *Sobresaliente*).
- **Exemplo:** um aluno do 3.º grado com 78% deve ver "Avanzado" no boletim, e não "8".
- **Opção nova sugerida:** "rótulo por faixa" no perfil, com duas partes:
  - uma lista de faixas de nota, cada uma com o seu rótulo, no idioma da escola;
  - uma exibição escolhida entre `numero`, `rotulo` e `numero_e_rotulo`.

  O cálculo continua numérico, e só a exibição muda. Uma "aprovação por rótulo" equivale a uma nota mínima.

### L5 · Regra diferente por ciclo ou grado no mesmo ano letivo (Argentina e Paraguai)

- **Regra provável:**
  - Em CABA e na PBA, o 1.º ciclo é conceitual e o 2.º é numérico.
  - Em CABA, a aprovação é "En proceso" (4/5) do 1.º ao 6.º grado e 6 no 7.º grado.
  - No Paraguai, pela imprensa, o 1.º ciclo teve regras próprias de promoção.
  - O perfil, porém, é **um por ano letivo** (ADR-0017), e não por série.
- **Exemplo:** na mesma escola e no mesmo ano, um aluno do 7.º grado com nota 5 está reprovado, e um do 5.º grado com nota 5 está aprovado.
- **Opção nova sugerida:** **variações do perfil por grupo de séries**, com escala ou rótulo, nota de aprovação e regra de promoção sobrepostas para um conjunto de séries (ex.: "1.º ciclo = 1.º a 3.º grado"). Os itens estruturais (períodos e média final) continuam únicos no ano. Isso exige que a turma tenha uma **série estruturada** e não só um nome livre: hoje a turma é um texto livre, "4ºB", conforme a entrevista de 2026-11-13.

### L6 · Grado sem retenção e promoção por conjunto de disciplinas

- **Regra provável:**
  - **Nacional:** 1.º e 2.º grado formam unidade pedagógica (Res. CFE 174/12), e um aluno do 1.º grado não fica retido.
  - **CABA:** a repetência só acontece com "No alcanzó" em Lengua e Matemática, do 2.º ao 7.º grado.
  - **Mendoza:** a promoção depende dos "espacios promocionales".
  - **Paraguai (pista de imprensa de 2021):** a promoção é "asistida" do 1.º ao 3.º grado.
- **Exemplo:**
  - Um aluno do 1.º grado com média 3 em Matemática hoje sairia "Reprovado por aproveitamento" (RN-08). O esperado é "Promovido (unidade pedagógica)", com acompanhamento.
  - Em CABA, um aluno do 4.º grado com "No alcanzó" em Ciencias Sociales, mas aprovado em Lengua e Matemática, é promovido.
- **Opção nova sugerida:**
  - (a) por série: `retencao_permitida = sim/não`, com o resultado "Promovido com acompanhamento";
  - (b) **regra de promoção do aluno** como opção fechada: `todas_as_disciplinas` (padrão do Brasil), `disciplinas_obrigatorias` (lista: ex. Lengua e Matemática) ou `percentual_minimo_de_disciplinas` (ex.: 60%, pista de Misiones).

  Hoje, a RN-08 decide o resultado por disciplina, e não há resultado do aluno no ano.

### L7 · Aprovação própria no exame e disciplina pendente para o ano seguinte

- **Regra possível:**
  - A nota de aprovação nas instâncias de dezembro e fevereiro pode ser diferente da nota do ano, e a nota final pode ter teto (ex.: aprovar com a nota mínima, e não com a nota do exame).
  - Na PBA, a imprensa noticiou em 2014 que os alunos poderiam "adeudar materias", ou seja, ser promovidos com disciplina pendente.
- **Exemplo:** aprovação do ano 7, aprovação no exame 4. O aluno com média 5 tira 6 em dezembro: pela opção atual fica reprovado; pela regra do exame fica aprovado, com 6 ou com 7 se houver teto.
- **Opção nova sugerida:** no `exame_final`, acrescentar:
  - `nota_aprovacao_exame` (padrão: a mesma do ano);
  - `nota_final_apos_exame`: `nota_do_exame`, `nota_aprovacao` (teto) ou `maior_entre_media_e_exame`.

  A "disciplina pendente" que atravessa o ano letivo é uma funcionalidade nova e fica para decisão de produto.
- **Situação (contrato do M9b, T15, 2026-11-19 e 2026-11-20):** o perfil passa a ter `exame_nota_final` com `nota_do_exame` (padrão, D-84 A), `media_com_exame` (D-84 C) e `limitada_a_aprovacao` (D-84 D, o "teto" desta lacuna), e a nota própria `exame_nota_aprovacao`, opcional na `nota_do_exame` e na `media_com_exame` (D-98 c). Com isso:
  - **a PY-05 cabe:** `nota_do_exame` com 1 ou 2 oportunidades (aprovado com 3) e, "com teto", `limitada_a_aprovacao` (aprovado com 2; essa variante não tem fonte);
  - **a AR-05 cabe**, inclusive a variante com aprovação própria 4 (Província de Buenos Aires, Res. 587/11, revogada pela 1650/24; vigência a confirmar): `nota_do_exame` com nota própria 4, e o aluno com média 5 aprova em dezembro com 6. **Este ponto saiu da lacuna** pela D-98 c;
  - **continua lacuna** o nome de cada oportunidade (*complementario*, *regularización*; *diciembre*, *febrero*/*marzo*), que no Paraguai **varia por grado**: a tela mostra "1ª oportunidade", e o nome fica para o vocabulário do perfil (ADR-0017, item 12), no M11;
  - **a data das oportunidades varia** no Paraguai: o calendário de 2025 põe as duas em fevereiro (Res. MEC 1963/2024), e em 2026-01-09 o MEC anunciou levar o exame para dezembro. O Alcance não limita a data do exame ao fim do ano letivo nem ao ano civil, então as duas cabem;
  - a "disciplina pendente" é o M9c (D-44, D-85), com o "acompanhar no ano seguinte" fora da Fase 1.

### L8 · Frequência por número de faltas e fração de falta (Argentina)

- **Regra possível:** no secundário argentino, o limite costuma ser um número de faltas (pista: "más de 25 inasistencias", CABA). A chegada atrasada pode valer meia falta ou um quarto de falta.
- **Exemplo:** 25 faltas inteiras e 2 atrasos de meia falta somam 26 faltas e ultrapassam o limite. Com 180 dias, 26 faltas ainda dão 85,6% de frequência, o que passaria por um mínimo de 75%.
- **Opção nova sugerida:**
  - `frequencia_criterio`: `percentual` (atual) ou `maximo_de_faltas`;
  - um estado de chamada "atraso" com fração configurável, que exige um código interno novo além de `P`, `F` e `FJ`.

  Pouco relevante para a primária, se a escola confirmar que ela não reprova por frequência.
- **Situação (M8b, [ADR-0019](../arquitetura/adr/0019-frequencia-por-disciplina.md)):** até o M11, a unidade da falta é a **aula** para todos os perfis, e a reprovação por frequência usa a frequência total do ano (D-75 A). A unidade "dia" e o limite por número de faltas continuam lacuna e entram no contrato do M11. Com a unidade "dia", a frequência por disciplina não teria sentido para a reprovação.

### L9 · Nota final por juízo global do docente (Argentina, Mendoza)

- **Regra provável:** a nota final é a "ponderación docente" dos aprendizados e das notas (nota oficial da DGE de Mendoza, 2022-05-24).
- **Conflito:** a regra inegociável 1 diz que a nota é derivada, nunca digitada.
- **Exemplo:** o professor tem 6, 7 e 6 nos dois períodos e na avaliação integradora, e lança 7 como nota final por julgamento.
- **Encaminhamento:** isto **não** é uma opção de cálculo, é uma decisão de produto. Proposta para registrar em `decisoes-pendentes.md`: "Uma escola cuja norma manda o professor definir a nota final (sem fórmula) pode usar o Alcance? Se sim, a nota final pode ser ajustada pelo professor, com justificativa e auditoria, dentro de ± 1 ponto da média calculada?"

### L10 · Informe descritivo e períodos intermediários qualitativos (Paraguai)

- **Regra provável:** a Res. 1525 (via ABC, 2020-08-25) exige uma "planilla numérica de calificaciones acompañada de un informe descriptivo" no fim do ano. Os resultados intermediários são "de manera cualitativa, es decir, de forma narrada".
- **Exemplo:** na etapa 1, o boletim mostra um texto ("Logra leer textos breves con fluidez…") e nenhuma nota. Na etapa 2, mostra a nota 4 e o informe.
- **Opção nova sugerida:**
  - um campo de **informe descritivo** por aluno e período, que é texto do professor e não entra no cálculo;
  - a opção de perfil `exibir_nota_no_periodo` (sim/não), para os períodos intermediários.

  Também é decisão de produto, a confirmar com a escola (perguntas P8 e P15 do questionário paraguaio).

---

### L11 · Limiar do alerta "frequência em risco" e a frequência mínima do perfil

- **Origem:** [D-70](decisoes-pendentes.md), adiada para o M11 pelo responsável em 2026-11-15.
- **Questão:** o alerta usa 80% fixo (RF-ANA-05). Com um perfil de frequência mínima alta (esperada no Paraguai e na Argentina), o aluno entre 80% e a mínima mais a margem reprova sem nunca aparecer "em risco".
- **A decidir com o `especialista-metodologia-regional`** quando os mínimos estiverem conferidos nas fontes: manter 80% (A), mínimo do perfil mais uma margem (B) ou um item do perfil com padrão 80% (C; a tendência da equipe).
- **Provisório:** 80% fixo.

### L12 · Regras de recuperação e exame fora do M9b

- **Origem:** [D-98](decisoes-pendentes.md#d-98--opções-extras-da-recuperação-e-do-exame-no-m9b-), decidida pelo responsável em 2026-11-20: estas regras ficam para o M11, como lacuna, e não entram no M9b.
- **Regras:**
  1. **Limite de disciplinas para o exame** (o aluno só faz exame em até N disciplinas). Dialoga com o `pendencia_maximo` do M9c (D-44, D-85).
  2. **Recuperação que substitui o instrumento de menor nota**, e não a média do período.
  3. **Recuperação semestral**, que age sobre dois períodos de uma vez.
  4. **Nota mínima para ter direito ao exame** (ex.: média do ano abaixo de 3 reprova sem exame).
  5. **Exame como caminho de quem reprovou por falta**, na Argentina (a confirmar). Hoje o exame não corrige a frequência (D-84, sub-pergunta 1 A).
- **Encaminhamento:** cada uma vira opção fechada no M11 se uma escola confirmar a regra, com fonte, caso de teste e o parecer do `guardiao-calculo`.

### L13 · Combinar percentuais ou notas na escala de faixas (mista e recuperação por média)

- **Origem:** [D-89](decisoes-pendentes.md#d-89--disciplina-mista-numa-escala-de-faixas-combinar-os-percentuais-ou-as-notas-) A e a observação de 2026-11-20.
- **Regra do sistema:** combinar os percentuais e aplicar a tabela uma vez, na mista e na recuperação por média.
- **Exemplo (Argentina, aprovação 7):** bimestre 0,45 (nota 5) e recuperação 0,80 (nota 8). Percentuais: 0,625, **nota 6, reprovado**. Notas: (5 + 8) ÷ 2 = 6,5, **nota 7, aprovado** (CT-M9-34c do contrato do M9).
- **A confirmar** com cada escola que usa tabela de faixas, no questionário do M11. Se a escola combinar as notas, é a alternativa C da D-89 (opção do perfil).

## 4. Dúvidas de negócio para `decisoes-pendentes.md`

Este documento não altera `decisoes-pendentes.md`. As dúvidas abaixo devem ser registradas lá pela equipe:

1. **Comparação com a nota de aprovação:** o aluno com 6,5 na escala de 1 a 10 (1 casa) e aprovação 7 está aprovado? Isto é, compara-se a nota arredondada exibida ou a exata? Com 0 casas e a tabela, a questão desaparece. Com casas decimais, ela decide aprovações.
2. **Nota final por julgamento do professor** (L9).
3. **Disciplina pendente** que passa ao ano seguinte (L7).
4. **Informe descritivo** por aluno (L10).
5. **Série estruturada na turma**, pré-requisito de L5 e L6.

---

## 5. Casos de teste propostos

Para o `guardiao-calculo` transformar em teste quando os modelos entrarem (M11).
- Todos os casos estão **"a confirmar"** até a escola responder o questionário.
- Os casos que dependem de opção nova estão marcados com a lacuna e só viram teste quando a opção existir.
- Bordas de faixa: o limite inferior é inclusivo, e o superior, exclusivo, exceto a última faixa, que inclui 100%. Isso é proposta: o contrato do M8 define.

### Paraguai (modelo: escala 1–5, 0 casas, tabela com exigência de 60%, 2 etapas, média simples, aprovação 2)

| Caso | Entrada | Resultado esperado | Fonte | Certeza |
| --- | --- | --- | --- | --- |
| PY-01 | Objetivos: 17 atingidos de 25 cadastrados (critério `cadastrados`) | 68% → **nota 2** (aprovado). Contraprova: com exigência de 70%, nota 1; com `proporcional` 1–5, 1 + 0,68 × 4 = 3,72 → 4, o que mostra por que o modelo usa tabela | Guia MEC (forma por faixas); imprensa (60%) | A confirmar |
| PY-02 | Bordas: 12/20 = 60%; 23/40 = 57,5%; 9/10 = 90%; 26/29 = 89,655…% | 2; 1; 5; 4 | Idem | A confirmar |
| PY-03 | Notas: prova escrita 28/40 e trabalho 18/20, com **peso = pontuação máxima** (40 e 20) | 46/60 = 76,67% → **nota 3**. Contraprova: com peso 1 em cada, (0,70 + 0,90) ÷ 2 = 80% → nota 4 (borda inclusiva) | Guia MEC (soma de pontos) | Provável (forma); a confirmar (valores) |
| PY-04 | Média final: etapa 1 com 65% (nota 2) e etapa 2 com 92% (nota 5) | Opção `simples`: 3,5 → **4**. Se a escola confirmar a L2: 78,5% → **3** | Nenhuma fonte para a média final | A confirmar |
| PY-05 | Exame: etapas 1 e 1 (média final 1). 1ª oportunidade: 58%. 2ª oportunidade: 72% (1 ou 2 oportunidades, a confirmar; nomes e meses variam, ver a tabela do modelo) | 1ª: nota 1, continua reprovado. 2ª: nota 3, **aprovado com 3**. A média original (1) fica guardada. Variante "com teto" (`limitada_a_aprovacao`), **sem fonte**: aprovado com 2 | Res. 1525 via imprensa (nomes); Res. MEC 1963/2024 (calendário 2025) | A confirmar. No contrato do M9: CT-M9-25 |

### Argentina (modelo: escala 1–10, 0 casas, tabela de 10 faixas, 3 trimestres, média simples, aprovação 7)

| Caso | Entrada | Resultado esperado | Fonte | Certeza |
| --- | --- | --- | --- | --- |
| AR-01 | Objetivos: 15 atingidos de 20 cadastrados | 75% → **nota 8** (aprovado) | Escala 1–10: Mendoza, PBA e CABA; tabela: proposta | A confirmar |
| AR-02 | Bordas: 13/20 = 65%; 32/50 = 64%; 19/20 = 95%; 0 de 12 avaliados como `NA` = 0% | 7 (aprovado); 6 (reprovado); 10; **1** (piso; nunca 0) | Idem; aprovação 7: PBA 1057/14 e 197/16, Mendoza 1949/DGE/22 | A confirmar |
| AR-03 | Notas: uma prova corrigida 4/10, peso 1 | 40% → **nota 4**. Contraprova: com `proporcional` 1–10, 4,6 → 5 (L3) | Proposta | A confirmar |
| AR-04 | Média final: trimestres com notas 6, 7 e 7; outro aluno com 5, 7 e 7 | 6,67 → **7** (aprovado); 6,33 → **6** (reprovado por aproveitamento) | Média simples: proposta | A confirmar |
| AR-05 | Intensificação: média final 5. Dezembro: 6. Fevereiro: 8 | Dezembro: continua reprovado (aprovação 7). Fevereiro: **aprovado com 8**, com a média 5 guardada. Com aprovação própria no exame igual a 4 (regra documentada da Província de Buenos Aires até 2024, Res. 587/11, revogada pela 1650/24; vigência a confirmar): **aprovado já em dezembro, com 6** (opção `nota_do_exame` com `exame_nota_aprovacao = 4`, D-98 c) | Mendoza 1949/DGE/22 (duas instâncias); PBA Res. 587/11 | Provável (instâncias); a confirmar (notas e vigência). No contrato do M9: CT-M9-26 |
| AR-06 | Unidade pedagógica: aluno do **1.º grado** com média final 3 em Matemática | **Promovido ao 2.º grado com acompanhamento**, e nunca "Reprovado". Depende da L6; hoje a RN-08 daria "Reprovado por aproveitamento" | Res. CFE 174/12 (nacional) | Provável |

## Fontes consultadas (2026-11-13)

**Oficiais**
- Paraguai:
  - Ley 1264/98 General de Educación ([BACN](https://www.bacn.gov.py/leyes-paraguayas/3766/ley-n-1264-general-de-educacion));
  - Ley 5749/2017, Carta Orgánica del MEC ([BACN](https://www.bacn.gov.py/leyes-paraguayas/5260/ley-n-5749-establece-la-carta-organica-del-ministerio-de-educacion-y-ciencias));
  - Agência IP, Res. 602/2020 ([ip.gov.py](https://www.ip.gov.py/ip/2020/07/23/mec-oficializa-criterios-generales-del-sistema-de-evaluacion-de-todos-los-niveles-educativos-acordado-durante-el-aty-guasu/));
  - páginas do MEC localizadas e não lidas, por conexão recusada: [Res. 146/2022](https://mec.gov.py/cms_v2/resoluciones/416411-146-2022-zarate2) e [guia de avaliação](https://www.mec.gov.py/cmsmec/wp-content/uploads/2009/05/evaluacion-del-aprendizaje5.htm).
- Argentina, nacional:
  - Ley 26.206 ([argentina.gob.ar](https://www.argentina.gob.ar/normativa/nacional/123542/actualizacion));
  - Res. CFE 174/12 ([Boletín Oficial CABA](https://boletinoficial.buenosaires.gob.ar/normativaba/norma/232661), [cópia DGCyE](https://abc.gob.ar/secretarias/sites/default/files/2024-12/RES_CGE_17412.pdf)).
- Argentina, CABA: Res. 2765/MEDGC/24 ([Boletín Oficial](https://boletinoficial.buenosaires.gob.ar/normativaba/norma/770898), [anexo](https://documentosboletinoficial.buenosaires.gob.ar/publico/PE-RES-MEDGC-MEDGC-2765-24-ANX.pdf), [nota do GCBA](https://buenosaires.gob.ar/gcaba_historico/noticias/nuevo-regimen-academico-para-el-nivel-primario-una-herramienta-para)).
- Argentina, Província de Buenos Aires:
  - Res. 1057/14 ([normas.gba.gob.ar](https://normas.gba.gob.ar/ar-b/resolucion/2014/1057/203015));
  - Res. 197/16 ([normas.gba.gob.ar](https://normas.gba.gob.ar/ar-b/resolucion/2016/197/201689));
  - [lista de normas da primária](https://abc.gob.ar/secretarias/areas/subsecretaria-de-educacion/educacion-primaria/educacion-primaria/normativas-primaria);
  - Res. Conjunta 1650/2024 ([normas.gba.gob.ar](https://normas.gba.gob.ar/ar-b/resolucion-conjunta/2024/1650/440121)).
- Argentina, Mendoza: Res. 1949/DGE/2022 ([nota da DGE](https://www.mendoza.gov.ar/prensa/la-dge-establecio-un-nuevo-regimen-de-calificacion-acreditacion-y-promocion-para-el-nivel-primario/)).

**Pistas (imprensa; não servem de base)**
- ABC Color: [2020-07-09](https://www.abc.com.py/edicion-impresa/locales/2020/07/09/no-habra-promedio-final-y-bajan-escala-de-exigencias/), [2020-08-25](https://www.abc.com.py/edicion-impresa/suplementos/escolar/2020/08/25/sistema-de-evaluacion-28/) e [2021-11-29](https://www.abc.com.py/nacionales/2021/11/29/mec-niega-que-haya-instrucciones-de-no-aplazar-a-alumnos-pero-si-hay-mayor-ponderacion/).
- Última Hora: [2014-05-26](https://www.ultimahora.com/el-mec-cambia-el-sistema-evaluacion-escolar-basica-n798193) e [2021-05-31](https://www.ultimahora.com/mec-plantea-evaluacion-cuantitativa-y-dar-mas-porcentaje-las-tareas-n2943664).
- Infobae, sobre CABA: [2025-04-25](https://www.infobae.com/educacion/2025/04/25/cambios-en-el-boletin-caba-modifica-la-forma-de-calificar-en-las-escuelas-primarias/).
