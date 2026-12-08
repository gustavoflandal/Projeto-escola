# Segurança e LGPD — Módulo de Ponto

> Derivado de: [segurança e LGPD do Alcance](../../arquitetura/seguranca-e-lgpd.md), [segurança e LGPD do RH](../../projeto-rh/03-arquitetura/seguranca-e-lgpd.md), [ADR-0010](../../arquitetura/adr/0010-autenticacao-e-sessao.md) e [ADR-0018](../../arquitetura/adr/0018-motor-de-auditoria.md). Use a skill `checklist-autorizacao` em toda rota nova.

## 1. O que muda com este módulo

O RH trouxe dado sensível de adulto para o banco. O Ponto traz três coisas novas, e cada uma tem peso próprio:

| O que entra | Grau | Por que é delicado |
| --- | --- | --- |
| **Localização do trabalhador** no instante da marcação | Pessoal, de alto impacto | Revela onde a pessoa estava. Mal desenhado, vira monitoramento |
| **Biometria facial** (se a escola ligar) | **Sensível** pela LGPD | Dado biométrico é categoria especial; não se troca de rosto se houver vazamento |
| **Registro de jornada** | Pessoal, com valor probatório | É documento que a escola e o funcionário podem usar um contra o outro em processo |
| Aparelhos pessoais vinculados | Pessoal | Liga a pessoa a um aparelho |

Além disso, o módulo coloca **um tablet na parede da escola** e **um aplicativo no celular do funcionário** — duas superfícies novas de ataque, ambas fora da sala da secretaria.

## 2. As regras duras

| Nº | Regra | Onde |
| --- | --- | --- |
| 1 | **Localização só no instante da marcação.** Sem leitura em segundo plano, sem histórico de deslocamento, sem tela de "onde está". A escola pode desligar a localização e o módulo continua funcionando | `RNT-10`, `CTT-29` |
| 2 | **Fora da cerca não bloqueia.** Registra e sinaliza. Bloquear puniria quem está em passeio, formação ou visita | `RNT-09` |
| 3 | **Biometria desligada por padrão**, com consentimento registrado e **método alternativo sempre disponível**. Recusar a face nunca impede registrar | `RNT-12`, `CTT-18` |
| 4 | **Modelo facial nunca chega ao servidor.** Fica cifrado no aparelho do totem; a comparação é local; a imagem é descartada após a comparação | `RNT-A3`, `CTT-42` |
| 5 | **Nada em dinheiro** no módulo | `RNT-13` |
| 6 | **Marcação imutável.** Nem o gestor, nem a migração, nem o suporte alteram | `RNT-03`, `CTT-01` |
| 7 | **O totem não lê nada.** Só cria marcação; não lista, não busca, não mostra espelho | `RNT-11`, `CTT-15` |
| 8 | **Nenhum dado de ponto em tela pedagógica** nem na área da família | `RNT-18` |

## 3. Base legal e transparência

| Item | Tratamento |
| --- | --- |
| Base legal do registro de jornada | Cumprimento de obrigação legal e execução do contrato de trabalho — não consentimento |
| Base legal da **biometria** | Aqui o consentimento é frágil, porque a relação é de emprego. Por isso: opcional, com alternativa equivalente e sem prejuízo a quem recusar. Se o advogado da escola entender que não há base adequada, a biometria **não se liga** ([Q-11](../04-projeto/questionario-escola-ponto.md)) |
| Base legal da **localização** | Execução do contrato, limitada ao mínimo: um ponto no instante do registro. A finalidade é verificar o local do trabalho, não acompanhar a pessoa |
| Aviso ao funcionário | Antes do primeiro uso, o aplicativo mostra, em linguagem simples, o que é coletado (hora, local no instante, aparelho), o que **não** é (localização contínua, acesso a contatos, fotos, agenda) e por quanto tempo é guardado. A aceitação é registrada |
| Direito de acesso | O autoatendimento **é** o atendimento: marcações, espelhos, ajustes, saldo |
| Direito de correção | Pelo pedido de ajuste, com rastro. A marcação original fica, porque é registro; o que muda é o tratamento |
| Direito de eliminação | Limitado pela obrigação de guarda do registro de jornada. Ao fim da retenção, **anonimização** |
| Encarregado | Contato exibido no aplicativo e no autoatendimento, vindo da configuração do RH |

## 4. Retenção

| Dado | Retenção **(provisório, confirmar** com a contabilidade e o advogado, [Q-13](../04-projeto/questionario-escola-ponto.md)**)** |
| --- | --- |
| Marcações e jornada apurada | Pelo prazo de guarda de documento trabalhista; depois, anonimizadas, preservando os indicadores |
| Espelhos e fechamentos | Mesmo prazo; são o documento do funcionário |
| Localização da marcação | Prazo **mais curto** que a marcação: passado o período de contestação configurado, a coordenada é apagada e fica só o indicador "dentro" ou "fora" da cerca. A marcação permanece íntegra, porque a coordenada não entra no hash |
| Consentimento de biometria | Enquanto vigente, mais o prazo de prova da revogação |
| Modelo facial no aparelho | Apagado na revogação do consentimento, na revogação do aparelho e no desligamento do funcionário |
| Anexos de ajuste (atestado) | Prazo curto configurável depois da decisão; o ajuste permanece sem o arquivo |
| Fila local do aplicativo | Apagada item a item na confirmação; nada fica depois de sincronizado |

A coordenada fora do hash é uma decisão de projeto: permite apagá-la sem quebrar a cadeia de integridade da marcação.

## 5. Autenticação dos coletores

| Coletor | Credencial | Cuidados |
| --- | --- | --- |
| **Aplicativo pessoal** | Pareamento por código de uso único gerado pelo gestor; sessão longa, por aparelho, revogável | Um funcionário pode ter mais de um aparelho; cada um aparece na lista e é revogável. Trocar de celular é revogar e parear de novo |
| **Totem** | Credencial do aparelho, mostrada **uma única vez** no cadastro, com papel `ponto_totem` e escopo de criar marcação | Tablet roubado: revoga-se numa tela. Nada de pessoal vai com ele, porque o totem não lê nada |
| **Web** | Sessão do Alcance | Nada novo |
| Escopo | A sessão do coletor **só** alcança `/api/v1/coletor/…`; o roteador recusa o resto | Teste percorre o roteador (`CTT-43`) |

## 6. Ameaças próprias e defesas

| Ameaça | Defesa |
| --- | --- |
| Funcionário registra de casa, dizendo que está na escola | Localização no instante, cerca virtual sinalizada, indicador de marcações fora da cerca. **Sinal, não bloqueio**: a chefia decide |
| Aplicativo de localização falsa | Detecção de provedor simulado na casca nativa, marcação sinalizada como suspeita (`RFT-APK-19`) |
| Relógio do aparelho adiantado | Hora oficial é do servidor; deriva medida e sinalizada; acima do limite, pendência de aprovação (`CTT-35`) |
| Um funcionário registra para o outro no totem | Identificação no ato; com face ligada, é o próprio rosto; sem face, o código é pessoal e trocável. Risco residual registrado e aceito, com o totem sob vista da portaria ([T-08](../04-projeto/decisoes-pendentes.md#t-08--biometria-facial)) |
| Chefe "arredonda" a marcação de alguém | Impossível: marcação imutável. Só ajuste, com autor, motivo e visível no espelho do funcionário |
| Gestor altera o mês fechado para esconder hora extra | Imutabilidade por gatilho; correção só na competência aberta, com referência |
| Remoção de marcações direto no banco | Cadeia de hash: a verificação aponta o NSR da quebra (`CTT-03`) |
| Tablet do totem levado | Revogação; nenhum dado pessoal no aparelho além dos modelos faciais cifrados, apagados na revogação |
| Aplicativo adulterado (APK modificado) | Marcação sempre validada no servidor: aparelho autorizado, funcionário ativo, duplicidade, intervalo. O aplicativo não decide nada (`RNT-A1`) |
| Vigilância do funcionário pelo módulo | Nenhuma rota devolve localização fora do contexto da marcação; nenhuma tela mostra trajeto; retenção curta da coordenada |
| Uso do ponto como pressão individual | `RNT-20`: nenhum ranking, nenhuma comparação pública |
| Exportação em massa de registro de jornada | Exige papel, marca de confidencialidade, registro em auditoria com a lista de funcionários |

## 7. Catálogo de auditoria do módulo

Entram no **mínimo obrigatório**, que nenhuma configuração desliga:

| Tela / ação | Cadeia |
| --- | --- |
| `ponto.marcacao` — criação (inclusive importada) | permanente |
| `ponto.ajuste` — solicitação, aprovação, recusa, ajuste de ofício | permanente |
| `ponto.fechamento` — conferência, aprovação, fechamento | permanente |
| `ponto.exportacao` — qualquer exportação, com os funcionários incluídos | permanente |
| `ponto.aparelho` — cadastro e revogação | permanente |
| `ponto.perfil` — alteração do perfil de jornada | permanente |
| `ponto.nivel` — mudança de nível de conformidade | permanente |
| `ponto.biometria` — ligar, desligar, consentir, revogar | permanente |
| `ponto.espelho` — geração, visualização pelo funcionário, contestação e resposta | permanente |
| `ponto.importacao` — aplicação de importação | permanente |
| `ponto.espelho` — leitura do espelho de **outro** funcionário | acesso |
| `ponto.localizacao` — qualquer consulta que devolva coordenada | acesso |

A marcação é auditada **e** encadeada: são duas garantias independentes. A auditoria diz quem fez; a cadeia diz que nada foi tirado.

## 8. Checklist antes de ligar o módulo numa escola

1. Módulo de RH ligado, com quadro cadastrado e vínculos vigentes.
2. Perfil de jornada preenchido e conferido pela direção, com os valores confirmados pela contabilidade.
3. Decisão escrita sobre o **nível de conformidade** ([T-01](../04-projeto/decisoes-pendentes.md#t-01--nível-de-conformidade)) e sobre a obrigatoriedade legal do registro na escola ([T-03](../04-projeto/decisoes-pendentes.md#t-03--a-escola-é-obrigada-a-registrar-ponto)).
4. Decisão escrita sobre **biometria** ([T-08](../04-projeto/decisoes-pendentes.md#t-08--biometria-facial)) e sobre **uso de celular pessoal** ([T-10](../04-projeto/decisoes-pendentes.md#t-10--uso-de-celular-pessoal-e-exposição-à-internet)), com parecer do advogado quando a biometria for ligada.
5. Aviso de privacidade específico do ponto entregue aos funcionários, com o que é e o que não é coletado.
6. NTP ativo no servidor, e o relógio conferido.
7. Aparelhos cadastrados, com os totens identificados e sob vista.
8. Prazos de retenção configurados, inclusive o prazo curto da coordenada.
9. Protótipo do coletor validado em aparelho real ([seção 7 da especificação do APK](../02-especificacao/especificacao-apk-coletor.md#7-validação-obrigatória-antes-de-fechar-a-tecnologia)).
10. Revisão do `seguranca-lgpd` concluída, com os achados resolvidos, em `docs/qualidade/revisoes/`.
11. No nível 2: certificado ICP-Brasil instalado com guarda documentada, e documentos do fornecedor registrados.
