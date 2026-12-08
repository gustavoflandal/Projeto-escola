# Implantação comercial e suporte (BC-20)

> Derivado de: [benchmark](../../produto/benchmark-clipescola.md) (BC-20), [guia de implantação](../../engenharia/implantacao.md), [entrega da versão 1.0](../../produto/entrega-2026-11-22.md).

Vender tudo numa contratação só funciona se a escola começa a usar rápido e sabe a quem recorrer. A referência de mercado promete a configuração inicial em cerca de 2h30. Este documento é o roteiro equivalente, a validar na primeira escola.

## 1. Modalidades de hospedagem (D-170)

| Modalidade | Quem opera | Para quem |
| --- | --- | --- |
| **Gerenciada** (proposta) | Nós: uma instância por escola numa VPS nossa, com cópia diária e restauração testada | Escola sem equipe de TI |
| **Na escola** | A escola, com o [guia de implantação](../../engenharia/implantacao.md) | Escola com servidor e TI |

## 2. Roteiro de implantação (meta: um dia útil)

| Etapa | Duração-alvo | Responsável | Saída |
| --- | --- | --- | --- |
| 0. Contrato e coleta | antes | Comercial | Planilha de alunos e responsáveis, calendário, disciplinas, professores, logotipo |
| 1. Instância no ar | 30 min | Nós | Pilha Docker, segredos, TLS, primeiro administrador com segundo fator |
| 2. Escola e ano letivo | 30 min | Nós com a coordenação | Perfil de avaliação (modelo do país), períodos, calendário |
| 3. Carga | 30 min | Nós | Importação com prévia (M22) ou extrator da planilha (H-601) |
| 4. Usuários | 20 min | Nós | Professores, vínculos, coordenação, secretaria |
| 5. E-mail | 15 min | Nós com a escola | Conta de envio testada (M13) |
| 6. Comunica | 30 min | Nós com a coordenação | Regras de comunicação, canais, convites por turma |
| 7. Lastro | conforme o meio de pagamento | Nós com o financeiro | Planos, contas, convênio |
| 8. Treinamento | 2 × 1h | Nós | Coordenação e professores; material em pt-BR e es |

## 3. Suporte

| Item | Proposta |
| --- | --- |
| Canal | E-mail e conversa no próprio sistema (canal "Suporte" na área interna, M20) |
| Horário | Dias úteis, horário comercial; definir por contrato |
| Níveis | N1: dúvida de uso (manual); N2: configuração e dados; N3: defeito (vira item no repositório) |
| Tempo de resposta | A definir por contrato (crítico: sistema fora do ar ou nota errada) |
| Central de ajuda | O manual (ajuda contextual) publicado também fora do sistema, sem dado de escola |
| Acesso aos dados da escola | Só com pedido registrado da escola; tudo na auditoria |

## 4. A fazer

- Medir a duração real de cada etapa na primeira implantação e corrigir esta tabela.
- Escrever o contrato de nível de serviço e o termo de operador de dados (LGPD) para a modalidade gerenciada.
- Montar a instância de demonstração comercial com dados fictícios (já existe o seed de volume, D-91).
