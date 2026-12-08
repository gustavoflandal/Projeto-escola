# Segurança e LGPD

> Derivado de: Especificação do Alcance, seção "Segurança e privacidade"; Especificação do Lastro, seção "Conformidade e ética".
> O sistema trata dados pessoais de **crianças**. A LGPD exige que o tratamento ocorra no melhor interesse do menor.

## Checklist de segurança (use em toda revisão)

### Autenticação
- [ ] Senha com no mínimo 10 caracteres, verificada contra lista de senhas vazadas
- [ ] Hash `argon2id`; nunca bcrypt com custo baixo, nunca hash simples
- [ ] Cookie de sessão `HttpOnly`, `Secure`, `SameSite=Strict`; expira após 8 h de inatividade
- [ ] Bloqueio progressivo após 5 tentativas erradas, com desbloqueio por e-mail
- [ ] Token de recuperação com 30 min de validade, uso único, guardado como hash
- [ ] Troca de senha obrigatória no primeiro acesso
- [ ] Segundo fator (TOTP): opcional para professor, obrigatório para administrador (fase a definir)

### Autorização: a regra central
- [ ] Toda rota que recebe `turmaId` confere o vínculo **antes** de qualquer leitura
- [ ] Rotas por `alunoId`, `objetivoId`, `anexoId` ou `chamadaId` resolvem primeiro a turma de origem e aplicam a mesma conferência
- [ ] Sem vínculo, a resposta é **404**; com vínculo e sem permissão, **403**
- [ ] Perfil e vínculo vêm da sessão no servidor, nunca do corpo ou do cabeçalho da requisição
- [ ] Professor especialista só altera objetivos e avaliações da **sua** disciplina
- [ ] Só o regente lança chamada e conteúdo diário
- [ ] Coordenação lê tudo e não edita avaliação (CT-24)
- [ ] Testes CT-20 a CT-25 passando
- [ ] Toda rota nova de `/api/v1` tem entrada no catálogo de auditoria (`internal/transporte/api/catalogo_auditoria.go`); o teste `TestTodaRotaTemTelaEAcao` falha sem ela (ADR-0018)

### Aplicação
| Risco | Proteção | Verificação |
| --- | --- | --- |
| Injeção de SQL | Somente consultas parametrizadas (`pgx` com `$1`) | Revisão + busca por `fmt.Sprintf` próximo de SQL |
| XSS | Escape padrão do React; nunca `dangerouslySetInnerHTML`; CSP restritiva | Cabeçalho CSP presente |
| CSRF | Token por sessão em toda escrita | Teste de escrita sem token resulta em 403 |
| Upload malicioso | Tipo pelo **conteúdo** (magic bytes), nome gerado pelo sistema, `Content-Disposition: attachment`, limites de tamanho | Testes com arquivo de extensão falsa |
| Enumeração | UUID + 404 uniforme | CT-20, CT-23 |
| Força bruta / abuso | Limite de taxa por conta e por IP | Teste de carga leve |
| Trânsito | TLS 1.3 + HSTS | Configuração do proxy |
| Repouso | Volume do banco e dos anexos cifrados | Procedimento de implantação |

## Pendências antes da produção

Itens que **bloqueiam a ida para produção** (M6), levantados na [revisão de segurança do M0](../qualidade/revisoes/2026-10-26-seguranca-m0.md):

| Item | Por quê | Como |
| --- | --- | --- |
| Segundo fator (TOTP) para administrador | Exigência da especificação; senha de administrador vazada dá acesso total | Implementar antes da homologação com dados reais |
| Papel de banco da aplicação com privilégio mínimo | Hoje a aplicação é dona das tabelas e poderia desligar o gatilho da auditoria (ADR-0005) | Papel de migração (dono) e papel de execução sem `UPDATE`/`DELETE`/`TRUNCATE` em `auditoria`; duas URLs de conexão |
| Imagens base fixadas por digest | Cadeia de suprimentos | `FROM …@sha256:…` no Dockerfile |
| Compose de produção com proxy TLS | `ALCANCE_URL_PUBLICA` e `ALCANCE_PROXIES_CONFIAVEIS` dependem dele | Entregável do M6 (D-13) |

## Anexos: o maior risco

Fotos de atividades podem conter **imagem de criança**.

1. Nenhum arquivo é servido por caminho direto ou URL pública. Toda entrega passa por `GET /anexos/{id}/conteudo`, que confere o vínculo.
2. O caminho em disco deriva do UUID (`/anexos/<ano>/<turma_id>/<escopo>/<anexo_id>.<ext>`), nunca do nome original.
3. A galeria nunca é exposta por link público. Compartilhar uma visão (RF-ANA-08) respeita a permissão de quem abre.
4. A escola precisa ter autorização de uso de imagem. O sistema exibe esse lembrete no primeiro envio.

## LGPD

| Aspecto | Tratamento |
| --- | --- |
| Base legal | Execução de contrato educacional e obrigação legal de registro escolar |
| Minimização | Sem dado sensível: saúde, religião, origem racial e biometria **não** são coletados |
| Responsáveis (D-07) | Só nome, parentesco, telefone e e-mail; **sem CPF nem endereço** no Alcance. Contatos visíveis a regente, coordenação e admin; o professor especialista não os vê. Alterações auditadas |
| Campo de observação | A interface orienta: "registro pedagógico; não registre comportamento nem saúde". Vale também para a observação por aluno no contraturno e para o motivo da falta justificada |
| Instrutor do contraturno (ADR-0016) | Terceiro com login próprio: vê só as atividades sob sua responsabilidade e o nome dos participantes; sem contatos, notas ou cadastro completo. A escola formaliza o acesso; toda gravação dele é auditada |
| Finalidade | Somente registro pedagógico; sem compartilhamento com terceiros |
| Retenção | Dados do ano letivo por 5 anos; anexos por 2 anos após o fim do ano |
| Direitos do titular | O responsável solicita à secretaria, que opera pelo perfil administrador |
| Encarregado (DPO) | Designado pela escola; o contato aparece no rodapé |
| Exportações | Todo PDF ou planilha leva marca de confidencialidade e é registrada pelo motor de auditoria **antes** do primeiro byte (falha fechada: se o registro falhar, nada é entregue). Vale para o boletim e para a planilha da própria auditoria |
| Logs | Nunca registram nome de aluno, conteúdo de observação nem arquivo |
| Incidentes | Procedimento documentado de notificação à ANPD e aos responsáveis |

## Dados reais no desenvolvimento

- A planilha `CHAMADA 4ºB -  2026.xlsx` tem dados reais e fica **fora do Git** (ver `.gitignore` e D-11).
- Testes automatizados e fixtures usam dados **anonimizados** (códigos `A01`…`A12`, como no exemplo da Figura 3 da especificação).
- Homologação usa cópia anonimizada. Produção nunca é copiada para máquina de desenvolvimento.

## Auditoria (M7b, ADR-0018)

| Aspecto | Tratamento |
| --- | --- |
| O que guarda de aluno | **Só identificadores** (`alunos_ids`). Nome, nascimento e contato do aluno nunca entram no registro; os nomes são resolvidos na tela de detalhe, com o vínculo conferido. Os estados guardam apenas o que mudou, com contatos mascarados. Logs técnicos seguem sem nome de aluno |
| Quem vê | Administração e coordenação. Professor e instrutor recebem 404. O acesso às telas de auditoria e a exportação da planilha são, eles próprios, registrados (obrigatórios) |
| Mínimo obrigatório | Chamada, avaliação, objetivo, fechamento, parâmetros de cálculo, aula extra e a exportação ou impressão de dados de aluno **não podem ser desligados** por nenhuma configuração. É gravado na transação da mudança: se o registro falhar, a mudança é desfeita |
| Cadeia de integridade | Cada registro é assinado na origem (HMAC) e selado em duas cadeias encadeadas (`permanente` e `acesso`). A verificação detecta adulteração, remoção, inserção fora de ordem e remoção da cauda. A cabeça da cadeia pode ser anotada fora do sistema para provar que registros recentes não foram apagados. Registros anteriores ao M7b têm integridade limitada: ficam cobertos só por contagem e resumo na gênese |
| Segredo `ALCANCE_AUDITORIA_SEGREDO` | **Guarde junto da cópia de segurança**, em local separado do banco. Sem o segredo original, os registros antigos **não verificam**, e o servidor se recusa a iniciar com um segredo diferente do que selou a trilha. O segredo de desenvolvimento é público: a verificação mostra "atenção" e não tem valor de prova. Fora do desenvolvimento ele é obrigatório. Ainda não existe subcomando de troca de segredo (pendência) |
| Cookie de dispositivo `alcance_dispositivo` | **Finalidade:** identificar o aparelho usado em cada registro de auditoria, para investigar acessos e alterações (segurança e prestação de contas). **Base legal:** legítimo interesse e obrigação de segurança do registro escolar (LGPD, art. 6º, VII e X); é **estritamente necessário** e dispensa consentimento. Assinado com o segredo, sem dado pessoal, `HttpOnly`, `SameSite=Strict`, `Path=/api`, **retenção de 400 dias**. **Recomendação:** a escola deve mencioná-lo na política de privacidade e na informação aos usuários |
| Retenção | Acessos por 1 a 60 meses (padrão 12), apagados em blocos mensais, com registro de `corte`. Alterações, impressões e exportações não são apagadas (política a definir, D-21) |
| Pendência | Papel de banco com `GRANT UPDATE` por coluna (`mac_origem`, `sequencia`, `chave`, `selada_em`) na tabela `auditoria`, junto do papel mínimo da lista acima |

## Backup

**O segredo da auditoria (`ALCANCE_AUDITORIA_SEGREDO`) entra no procedimento:** guarde-o junto de cada cópia, em local separado do banco; sem ele os registros antigos não verificam.

`pg_dump` diário às 2h com retenção de 30 dias, mais uma cópia semanal retida por 1 ano. Sincronização diária dos anexos. Teste de restauração trimestral, com o resultado registrado. RPO de 24 h e RTO de 4 h.

## Separação pedagógico × financeiro (quando o Lastro existir)

Essas regras são **ausência de funcionalidade**, verificadas por teste (CF-50 a CF-56):
- professor e coordenação não têm **nenhuma** rota do Lastro;
- nenhuma tela pedagógica mostra dado financeiro;
- nenhuma operação pedagógica consulta o Lastro;
- não existe relatório que cruze dívida com desempenho;
- a cobrança nunca é endereçada ao aluno.
