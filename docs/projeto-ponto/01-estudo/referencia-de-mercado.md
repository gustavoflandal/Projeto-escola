# Referência de mercado — controle de ponto

> Origem: o responsável indicou, em 2026-12-05, a página de controle de ponto da **VR** (`vr.com.br/controle-de-ponto`) como referência de ideias. Este documento registra o que foi lido lá em 2026-12-05 e o compara com o desenho do módulo.
>
> Mesma função do [benchmark da ClipEscola](../../produto/benchmark-clipescola.md) para o Comunica e do [estudo de paridade](../../projeto-financeiro/02-estudos/estudo-paridade-clipescola.md) para o financeiro: a referência serve para **alinhar funcionalidades**, não para copiar produto.

## 1. O que a referência oferece

Resumo do que a página apresenta, em palavras próprias:

| Recurso | Como aparece lá | Vale para o Alcance? |
| --- | --- | --- |
| **Registro por WhatsApp** | O funcionário manda uma mensagem com a localização | **Não.** Depende de plataforma de terceiro, tira a hora do controle do sistema e enfraquece a integridade da marcação. Registrado como alternativa recusada ([T-06](../04-projeto/decisoes-pendentes.md#t-06--canais-de-registro)) |
| **Reconhecimento facial pela câmera** | Biometria facial no registro | **Sim, opcional e desligado por padrão.** É o que resolve o tablet compartilhado sem senha. Biometria é dado sensível: exige consentimento e método alternativo sempre disponível (`RNT-12`) |
| **QR Code do trabalhador** | Código único por pessoa | **Sim.** É o método de entrada do modo totem, mais simples e sem dado sensível |
| **Registro simples com hora e localização** | Marcação básica | **Sim.** É o modo pessoal do aplicativo |
| **Ponto offline** | Registra sem internet | **Sim, e é requisito, não diferencial.** Escola tem ponto morto de sinal; o portão de serviço costuma ser um deles (`RFT-APK-05`) |
| **Um aparelho para vários trabalhadores** | Tablet compartilhado, por QR ou face | **Sim.** É o modo totem (`RFT-COL-04`) |
| **Cerca virtual com aviso** | Delimita a área e notifica a marcação fora dela | **Sim, com uma diferença importante:** na escola, a marcação fora da cerca **não é bloqueada**, é marcada. Passeio, formação e visita são trabalho legítimo fora da escola (`RNT-09`) |
| **Gestão de jornada em tempo real** | Acompanhamento das horas | **Sim**, no painel "quem está na escola agora" |
| **Mais de 20 relatórios personalizáveis** | Relatórios sobre a jornada | **Parcialmente.** O módulo entrega os relatórios que a escola usa, com exportação; quantidade de relatórios não é objetivo |
| **Integração com sistemas de folha** | Importação e exportação, com cálculo de horas extras, faltas e adicionais | **Pela fronteira:** o ponto entrega ao **RH**, e o RH exporta à folha. Um caminho só, e nenhuma dupla verdade |
| **Conformidade com a Portaria 671** | Declarada na página | **Esta é a diferença mais importante.** Ver seção 3 |
| **Escala como produto separado** | Vendida à parte | **Não.** Escala e jornada prevista estão dentro do módulo, e a jornada docente vem da grade. Coerente com a plataforma única de 2026-11-24 |
| **Aplicativo com ponto, benefícios e rotas** | Superaplicativo da operadora | **Não.** O aplicativo do Alcance registra ponto; benefício e rota não são do negócio |

A página não descreve consulta de espelho, pedido de ajuste nem abono pelo funcionário — e **é justamente aí que o módulo pode ser melhor**, porque o espelho acessível e o ajuste com rastro são o que evita conflito e dá valor probatório ao registro.

## 2. O que o mercado faz e o módulo não vai fazer

| Prática comum | Por que não |
| --- | --- |
| Bloquear a marcação fora da cerca virtual | Na escola, penaliza quem foi ao passeio ou à formação. O módulo registra e sinaliza, e a chefia trata |
| Registro por canal de terceiro (mensageiro) | Hora e integridade fora do controle do sistema |
| Rastreamento de localização durante a jornada | Vigilância; o módulo só lê a localização no instante da marcação |
| Vender escala, ponto e jornada como módulos separados | Contraria a decisão de plataforma única |
| Prometer conformidade sem os arquivos | Ver seção 3 |

## 3. A diferença que importa: conformidade declarada

Os produtos de ponto do mercado se apresentam como **REP-P**, com registro no INPI, geração de AFD e AEJ assinados, comprovante por marcação e espelho — o conjunto descrito em [conformidade](conformidade-portaria-671.md).

O módulo do Alcance **não nasce nesse nível**, e isso precisa estar claro em toda conversa comercial:

| | Produto de ponto do mercado | Módulo do Alcance, nível 1 | Módulo do Alcance, nível 2 (`MT8`) |
| --- | --- | --- | --- |
| Registra e trata jornada | Sim | Sim | Sim |
| Espelho ao funcionário | Às vezes | Sim | Sim |
| Conhece aula, grade, hora-atividade e substituição | **Não** | **Sim** | **Sim** |
| AFD e AEJ assinados | Sim | Não (importa AFD de terceiro) | Sim |
| Comprovante por marcação | Sim | Marcação com NSR e hash, sem valor de comprovante legal | Sim |
| Registro no INPI e responsabilidade de fornecedor | Sim | Não | Sim, assumida pelo responsável |

**Conclusão estratégica.** Competir por conformidade é competir no terreno do outro, com o custo e o risco do outro. O terreno do Alcance é o **conhecimento da escola**: a jornada que nasce da grade, a aula dada como evidência, a substituição que vira jornada, o calendário escolar que muda o previsto, e um fornecedor só para tudo. Para a escola obrigada ao registro formal, o caminho honesto e barato é **manter o relógio homologado e trazer o tratamento para o Alcance** (nível 1, subdomínio `IMP`) — e subir para o nível 2 quando houver decisão consciente, advogado e escola pagando.

## 4. Levantamento que ainda falta

| Pendência | Antes de |
| --- | --- |
| Comparar com dois ou três produtos de ponto voltados a escola, se existirem, e com o módulo de ponto dos ERPs escolares brasileiros | `MT0` |
| Levantar preço praticado por funcionário por mês nos produtos de ponto, para dimensionar o valor do módulo na contratação única | `MT0` |
| Confirmar o que a escola-piloto usa hoje: relógio, caderno, planilha, e qual arquivo o equipamento gera ([Q-07](../04-projeto/questionario-escola-ponto.md)) | `MT0` |
