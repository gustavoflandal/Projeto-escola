# Visão e escopo — plataforma única

> Derivado de: [D-166](../../produto/estagio-esforco-e-roadmap-plataforma.md#d-166--plataforma-única-tudo-numa-só-contratação-), [benchmark](../../produto/benchmark-clipescola.md), [estágio e roadmap](../../produto/estagio-esforco-e-roadmap-plataforma.md).

## 1. A oferta

Uma escola contrata **uma vez** e recebe:

| Parte | O que a escola ganha | Situação |
| --- | --- | --- |
| **Alcance** | Diário de classe completo: chamada, conteúdo, avaliação por objetivos e por prova, recuperação, boletim, painel, auditoria, bilíngue, Mercosul | Versão 1.0 pronta |
| **Alcance Comunica** | Canal oficial com as famílias: comunicados com ciência, conversas supervisionadas, notificações, aplicativo | Especificado |
| **Lastro** | Cobrança: contratos, parcelas, boleto, Pix, portal do responsável | Especificado (outro repositório) |
| **Complementos (esta pasta)** | Secretaria, ocorrências, matrícula, saúde, infantil, rotina, atendimento, chegada, comunicação interna, materiais, importação | Este documento |

O responsável pela escola **não escolhe módulos**. Ele liga ou desliga **funcionalidades** por configuração (por exemplo, o espaço da educação infantil numa escola só de fundamental), mas nada é vendido à parte.

## 2. Princípios

1. **Um cadastro só.** O aluno, a família e o professor são cadastrados uma vez e usados por todas as partes. Nenhum complemento tem cadastro próprio de pessoa.
2. **Uma entrada só por pessoa.** A equipe usa a conta do Alcance (com segundo fator na administração e na coordenação, M12). A família usa a conta do Comunica, e o portal do Lastro entra com ela (D-167, opção A: OIDC).
3. **O que a família vê passa pelo Comunica.** Nenhum complemento abre uma segunda área da família.
4. **Pedagógico e financeiro separados.** Nenhuma funcionalidade daqui mostra dívida em tela pedagógica ou condiciona ato pedagógico a pagamento (regra 13).
5. **Configuração, não código.** Categorias, prazos, quem vê o quê, textos de documento oficial, campos por país: tudo vem de configuração da escola ou do perfil regional.
6. **Dado sensível pede mais cuidado, não menos funcionalidade.** Saúde, ocorrências e rotina de bebês têm acesso mínimo, leitura auditada e nunca aparecem em notificação.

## 3. Mapa: lacuna → bloco → dono → marco

| Lacuna | Bloco (`SUB`) | Dono | Marco | Onda |
| --- | --- | --- | --- | --- |
| BC-01 Ocorrências | `OCO` | Alcance | M14 | 1 |
| BC-02 Secretaria (base: estudante entre anos, ficha, documentos de identificação) | `EST` | Alcance | M15 | 1 |
| BC-09 Atualização cadastral pela família | `CAD` | Comunica (proposta) → Alcance (aprovação) | MC10 | 1 |
| BC-20 Implantação e suporte | — | Operação | [05-operacao](../05-operacao/implantacao-comercial-e-suporte.md) | 1 |
| BC-15 Captação e pré-matrícula (sem multicanal) | `CAP` | Alcance | M16 | 2 |
| BC-14 Matrícula e rematrícula online | `MAT` | Alcance (vaga, turma, documentos) + Lastro (contrato, taxa, aceite) | M17 + `LP-01` a `LP-05` | 2 |
| BC-06 Saúde do aluno | `SAU` | Alcance (ficha) + Comunica (envio pela família) | M18 | 3 |
| BC-07 Educação infantil | `INF` | Alcance (nível, rotina) + Comunica (diário no app) | M19 + MC11 | 3 |
| BC-03 Recorrência, BC-04 Vídeo, BC-05 Cardápio | `REC`, `MID`, `CAR` | Comunica | MC12 | 3 |
| BC-08 Atendimento agendado, BC-12 Chegada e saída | `ATD`, `CHG` | Comunica | MC13 | 3 |
| BC-10 Comunicação interna | `INT` | Alcance (área da equipe) | M20 | 3 |
| BC-02 Secretaria (documentos oficiais, histórico, transferência) | `HIS` | Alcance | M21 | 4 |
| BC-18 Importação, exportação e API | `IMP` | Alcance | M22 | 4 |
| BC-17 Lista de materiais | `LMT` | Comunica | MC14 | 5 |

Os blocos já especificados no Comunica (espaço da turma, calendário, autorização de saída, enquetes, janela pedagógica) **não se repetem aqui**: seguem a [especificação do Comunica](../../projeto-comunicacao/02-especificacao/especificacao-modulo-comunicacao.md), com a antecipação da janela pedagógica proposta na D-168.

## 4. Condicionados a decisão (sem especificação detalhada)

| Lacuna | Decisão | Enquanto não houver resposta |
| --- | --- | --- |
| BC-11 Sala de aula virtual e aulas ao vivo | D-171 | O espaço da turma aceita **link** para a ferramenta da escola |
| BC-13 WhatsApp e SMS | D-173, C-10 | Push, e-mail e central de notificações |
| BC-15 Atendimento multicanal (redes sociais, chat do site) | D-173 | Captação só por formulário público e cadastro pela secretaria (M16) |
| BC-16 Loja da escola | D-167 e Lastro | Registrada como pedido ao Lastro (`LP-07`) |
| BC-19 Redes com várias unidades | D-170 | Uma instância por unidade (ADR-0008) |

## 5. Fora do escopo

| Item | Por quê |
| --- | --- |
| Catraca, leitor facial, GPS do responsável | Equipamento e risco próprios (estudo do Comunica, seção 6) |
| Prontuário médico, receituário, diagnóstico | Não é papel da escola; a ficha de saúde guarda só o que a escola precisa para cuidar do aluno (`RNP-05`) |
| Comparador de preços e compra dentro do app | Depende de parceria; a lista de materiais é só checklist (PU-18) |
| Contabilidade, folha de pagamento, compras da escola | Fora do problema da plataforma |
| Integração com sistemas de governo por envio automático | Começa por **exportação de arquivo** (M22); o envio direto vem por país, depois |
