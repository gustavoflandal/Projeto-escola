# Especificação — aplicativo de registro de ponto (APK)

> Derivado de: pedido do responsável em 2026-12-05 ("o apk específico para registro do ponto"); [especificação do módulo](especificacao-modulo-ponto.md); decisões de APK já tomadas no Alcance Comunica ([C-03](../../projeto-comunicacao/04-projeto/decisoes-pendentes.md#c-03--forma-do-aplicativo), [C-17](../../projeto-comunicacao/04-projeto/decisoes-pendentes.md#c-17--distribuição-do-apk-e-iphone), [C-22](../../projeto-comunicacao/04-projeto/decisoes-pendentes.md#c-22--um-apk-para-todas-as-escolas-ou-um-por-escola-)).

## 1. O que é, e por que é um aplicativo à parte

**O que é:** um aplicativo pequeno, de uma função — registrar ponto — usado em dois modos:

| Modo | Onde roda | Quem usa |
| --- | --- | --- |
| **Pessoal** | Celular do próprio funcionário | Professor, coordenação, quem tem celular e aceita usá-lo |
| **Totem** | Tablet ou celular da escola, fixo na entrada | Serviços gerais, cozinha, portaria, e qualquer um que não use o modo pessoal |

**Por que não é uma tela dentro do Alcance Comunica:**

| Razão | Detalhe |
| --- | --- |
| Público diferente | O Comunica é das **famílias**; o ponto é dos **funcionários**. Juntar os dois num aplicativo coloca o registro de jornada no mesmo lugar que o recado da escola |
| Função única | O coletor abre na tela de registro, com um botão. Qualquer coisa a mais atrasa quem está no portão às 6h30 |
| Modo totem | Um aplicativo que fica ligado num tablete na parede, sem sessão pessoal, não pode conter nada mais |
| Exigências próprias | Câmera, localização confiável, fila offline com integridade, identificação do aparelho, tela travada |
| Risco | Um defeito do Comunica não pode impedir alguém de registrar ponto, e vice-versa |

O aplicativo é **do ponto**, não "mais um" do Alcance: a decisão de quantos aplicativos a escola distribui está em [T-05](../04-projeto/decisoes-pendentes.md#t-05--tecnologia-do-apk-coletor).

## 2. Tecnologia — proposta e alternativa

O Comunica decidiu, na C-22, usar uma **casca do tipo atividade web confiável (TWA)**, sem código Android. Para o ponto, essa escolha **não basta**, e a divergência é deliberada:

| Exigência do coletor | TWA (como no Comunica) | Casca nativa (Capacitor) |
| --- | --- | --- |
| Fila offline que não se perde | Armazenamento do navegador, que o sistema pode limpar | Armazenamento do aplicativo, com banco local |
| Detectar localização falsa (aplicativo de GPS falso) | **Não consegue** | Consegue consultar se a localização vem de provedor simulado |
| Identificar o aparelho de forma estável | Frágil; o identificador do navegador muda | Identificador do aplicativo, estável e revogável |
| Modo totem travado na tela | Tela cheia, mas o usuário sai | Fixação de tela e modo quiosque |
| Câmera para reconhecimento facial | Funciona, com limitações | Controle melhor da câmera e do processamento local |
| Hora confiável | Hora do aparelho, manipulável | Idem, mas com detecção de ajuste manual e comparação com o servidor |
| Custo | Nenhum código Android | **Projeto Android a manter**, por um desenvolvedor solo |

**Proposta (a confirmar em [T-05](../04-projeto/decisoes-pendentes.md#t-05--tecnologia-do-apk-coletor)):** entrega em duas etapas.

1. **`MT3` — coletor web instalável (PWA) e TWA**, no mesmo caminho do Comunica, com fila offline, localização e QR. Serve o modo pessoal e já substitui o caderno. Zero código Android.
2. **`MT4` — casca nativa**, quando o modo totem e as defesas contra fraude entrarem. É aí que o custo se justifica, e não antes.

Assim a escola tem registro funcionando cedo, e o código Android só nasce quando há exigência que o peça. A decisão de pular direto para a casca nativa é legítima e fica com o responsável.

## 3. Distribuição

Segue a decisão já tomada pelo responsável para o Comunica (C-17), que vale igual aqui:

| Item | Como fica |
| --- | --- |
| Onde fica o APK | Pasta da **própria instância da escola**, servida por HTTPS, com página de instruções, versão e código de verificação |
| Loja | Sem loja, como o APK do SyncroFin. Baixa-se por link |
| Um APK por escola | Sim, preso ao endereço da escola, gerado por script (`ferramentas/apk-ponto`), com identificador próprio (`…ponto.<escola>`) |
| Assinatura | Chave única para todas as escolas, guardada fora do repositório. Perder a chave impede atualizar quem já instalou |
| Atualização | Sem loja não há atualização automática: o aplicativo confere a versão ao abrir e avisa. O conteúdo vem do servidor, então a maior parte das mudanças chega sem reinstalar |
| iPhone | Sem APK: instala-se pela tela inicial do Safari. O modo pessoal funciona; o **modo totem fica só no Android**, por causa da fixação de tela ([T-05](../04-projeto/decisoes-pendentes.md#t-05--tecnologia-do-apk-coletor)) |
| Aviso do Android | A página traz o passo a passo ilustrado do alerta de "instalar aplicativo de fonte desconhecida", que todo funcionário vai ver |

## 4. Requisitos do aplicativo — `APK`

| ID | Requisito | Prio. |
| --- | --- | --- |
| `RFT-APK-01` | Abrir direto na tela de registro, com o previsto de hoje e um botão grande; nada entre abrir e registrar | 1 |
| `RFT-APK-02` | Registrar entrada, saída, início e fim de intervalo, com o tipo sugerido pelo estado do dia e trocável pelo funcionário | 1 |
| `RFT-APK-03` | Mostrar o **recibo** depois do registro: tipo, hora oficial, NSR e código de verificação | 1 |
| `RFT-APK-04` | Mostrar o dia: previsto, marcações já feitas, pendências, e o próximo registro esperado | 1 |
| `RFT-APK-05` | **Funcionar sem rede:** gravar na fila local, informar com clareza que está guardado e não enviado, e sincronizar sozinho quando a rede voltar | 1 |
| `RFT-APK-06` | Enviar cada item da fila com um **identificador gerado no aparelho**, para que o reenvio não duplique | 1 |
| `RFT-APK-07` | Capturar a localização **só no instante do registro**, nunca em segundo plano, e funcionar mesmo se o funcionário negar a permissão (registrando a ausência de localização) | 1 |
| `RFT-APK-08` | Comparar a hora do aparelho com a do servidor e sinalizar diferença acima do limite configurado | 1 |
| `RFT-APK-09` | Guardar a fila local **cifrada**, com o mínimo de dado: funcionário, tipo, hora, local, identificador | 1 |
| `RFT-APK-10` | Identificar-se por **aparelho cadastrado**, com credencial revogável pela escola | 1 |
| `RFT-APK-11` | Conferir a versão ao abrir e avisar quando houver versão nova, com o link | 1 |
| `RFT-APK-12` | Consultar o **espelho do mês** e o histórico das próprias marcações | 2 |
| `RFT-APK-13` | Solicitar **ajuste ou abono** pelo aplicativo, com motivo e anexo opcional | 2 |
| `RFT-APK-14` | Receber aviso de espelho disponível e de ajuste decidido | 2 |
| `RFT-APK-15` | **Modo totem:** tela neutra sem nome de ninguém; identificação por código ou QR; confirmação visível por poucos segundos; volta sozinho à tela neutra | 1 |
| `RFT-APK-16` | **Modo totem:** fixação de tela, para que não se saia do aplicativo sem a senha do aparelho | 2 |
| `RFT-APK-17` | **Modo totem:** nenhuma listagem de funcionários, nenhum espelho, nenhum cadastro — só registrar | 1 |
| `RFT-APK-18` | **Modo totem:** reconhecimento facial opcional, com o modelo comparado **no aparelho**, sem enviar imagem ao servidor, e sempre com método alternativo | 2 |
| `RFT-APK-19` | Detectar localização de provedor simulado e marcar a marcação como suspeita, sem bloqueá-la | 2 |
| `RFT-APK-20` | Acessibilidade: alvo de toque grande, contraste alto, legível sob o sol, uso com uma mão, leitor de tela | 1 |
| `RFT-APK-21` | Interface em `pt-BR` e `es`, pelo mesmo dicionário do Alcance | 1 |
| `RFT-APK-22` | Nenhum dado de aluno, nenhuma tela pedagógica e nenhum acesso ao resto do Alcance dentro do coletor | 1 |

## 5. Regras próprias do aplicativo

### RNT-A1 · O aplicativo nunca decide a jornada
O coletor **registra**. Não calcula atraso, não aplica tolerância, não decide se houve hora extra. Tudo isso é do servidor, num lugar só. O aplicativo mostra o que o servidor devolve.

### RNT-A2 · A fila só esvazia com confirmação
Um item sai da fila local quando o servidor confirma a gravação, com NSR. Falha de rede, erro do servidor ou aplicativo fechado não perdem marcação. A fila é visível ao funcionário, com a contagem de pendentes.

### RNT-A3 · Nada de biometria no servidor
Se a escola ligar o reconhecimento facial, o modelo matemático do rosto fica **no aparelho do totem**, cifrado, e a comparação acontece lá. O servidor recebe "funcionário F01, confirmado por face", nunca a imagem nem o modelo. A fotografia capturada é descartada depois da comparação, salvo configuração explícita em contrário, registrada e justificada.

### RNT-A4 · O totem é um aparelho, não uma pessoa
A credencial do totem é do aparelho, com papel `ponto_totem`, e só cria marcação. Tablet perdido ou roubado se revoga numa tela, e nenhum dado pessoal vai embora com ele — exceto os modelos faciais locais, que a revogação também apaga no próximo contato e que são inúteis fora do aplicativo.

### RNT-A5 · Permissão negada não impede registrar
Negar localização, câmera ou notificação **não** impede o registro. O que falta é registrado como ausente, e a escola trata. Um coletor que só funciona com todas as permissões concedidas vira coação.

### RNT-A6 · O coletor não é porta de entrada do Alcance
Do coletor não se chega a nenhuma tela pedagógica, administrativa ou de RH. Sessão própria, escopo próprio, e o servidor recusa qualquer rota fora do escopo do coletor.

## 6. Casos de teste do aplicativo

| ID | Caso | Resultado esperado |
| --- | --- | --- |
| `CTT-31` | Registrar em modo avião e voltar a ter rede 2 h depois | Marcação na fila, enviada sozinha, marcada como offline, com as duas horas |
| `CTT-32` | Fechar o aplicativo com a fila cheia e reabrir | Fila intacta; nada perdido |
| `CTT-33` | Reenviar a fila duas vezes | Nenhuma duplicata |
| `CTT-34` | Negar a permissão de localização e registrar | Registro aceito, sem coordenada, com o motivo registrado |
| `CTT-35` | Adiantar o relógio do aparelho em 40 min e registrar offline | Diferença detectada, marcação sinalizada, pendência de aprovação |
| `CTT-36` | Usar um aplicativo de localização falsa | Marcação aceita e sinalizada como suspeita |
| `CTT-37` | Totem: tentar sair do aplicativo sem a senha | Bloqueado pela fixação de tela |
| `CTT-38` | Totem: tela após um registro | Volta à tela neutra em poucos segundos, sem nome na tela |
| `CTT-39` | Totem: chamar rota de espelho com a credencial do aparelho | **404** |
| `CTT-40` | Revogar o aparelho e tentar registrar | Recusado, com mensagem clara, sem apagar a fila pendente |
| `CTT-41` | Face habilitada e rosto não reconhecido | Oferece o método alternativo imediatamente, sem travar o funcionário |
| `CTT-42` | Procurar envio de imagem de rosto ao servidor no tráfego | Nenhum |
| `CTT-43` | Abrir o coletor e tentar chegar a qualquer tela do Alcance | Impossível; o servidor recusa fora do escopo |
| `CTT-44` | APK de uma escola apontado para outra instância | Recusado: o aplicativo é preso ao endereço da escola |
| `CTT-45` | Versão nova publicada | O aplicativo avisa ao abrir, com o link |

## 7. Validação obrigatória antes de fechar a tecnologia

No mesmo espírito da C-22 do Comunica, um **protótipo em aparelho real** antes de qualquer promessa, cobrindo:

1. instalação por link, com o alerta do Android;
2. registro com rede, sem rede, e sincronização depois;
3. fila sobrevivendo a fechar o aplicativo e reiniciar o aparelho;
4. localização no instante do registro, com e sem permissão;
5. fixação de tela no modo totem, em tablet barato;
6. reconhecimento facial no aparelho, com tempo de resposta medido e com luz ruim;
7. consumo de bateria do modo totem ligado o dia inteiro;
8. um aparelho antigo e barato, porque é o que a escola compra.

Se a PWA ou a TWA falharem em 2, 3 ou 5, a casca nativa deixa de ser etapa 2 e passa a ser a etapa 1.
