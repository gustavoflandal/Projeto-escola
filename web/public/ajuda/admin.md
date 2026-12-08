# Administração

A tela de administração concentra as configurações globais da escola: parâmetros pedagógicos, cadastro de turmas, vínculos de disciplinas e gerenciamento de usuários.

## Perfil de avaliação

Na aba **Perfil de avaliação**, escolha o ano letivo e veja como as notas daquele ano são calculadas. Só a administração edita; a coordenação vê em modo de leitura.

- **Escala e conversão**: nota mínima e máxima, casas decimais e como o percentual de êxito vira nota (proporcional ou por faixas: "a partir de 60% a nota é 2").
- **Períodos e média final**: média simples ou ponderada (os pesos só aparecem na ponderada) e o critério da média anual (`exata` ou `arredondada`).
- **Aprovação**: a nota mínima, a base da comparação (nota exibida ou exata) e se o aluno pode ser reprovado.
- **Frequência**: o percentual mínimo e se a falta justificada conta como falta.
- **Cálculo da nota do período**: dividir pelos objetivos `cadastrados` (como a planilha) ou só pelos `avaliados`.
- **Expressão do resultado**: número, conceito ou os dois, com a tabela de conceitos.
- **Ajuste da nota final pelo professor**: desligado, limitado (com um limite) ou livre.
- **Ajustes por série**: uma série pode ter nota de aprovação, expressão ou ajuste da nota final próprios. Cada item fica "igual ao ano" ou tem valor próprio.

**Itens travados.** Na primeira avaliação lançada no ano, a estrutura do perfil trava: escala, conversão, quantidade de períodos, pesos, forma da média final, frequência de falta justificada e a forma e as notas de corte dos conceitos. Eles aparecem desabilitados, com um cadeado e a palavra "travado". Os itens de política (nota de aprovação, frequência mínima, critérios, nomes dos conceitos e ajuste da nota final) continuam editáveis.

Ao gravar, o sistema mostra a quantas disciplinas e alunos a mudança se aplica e pede confirmação. Se outra pessoa alterar o perfil enquanto você edita, aparece um aviso com o botão **Recarregar o perfil**.

A aba **Escola** não tem mais os parâmetros de cálculo: eles ficam no perfil de cada ano.

## Anos letivos

Ao criar um ano letivo, escolha o modelo do perfil (por enquanto, Brasil) e de 2 a 6 períodos (4 são sugeridos). O peso de cada período se edita no perfil. Com o perfil travado, não é possível mudar a quantidade de períodos, e um período com objetivos, dias letivos ou fechamento não pode ser removido.

## Cadastro de turma

Toque em **Nova turma** para criar uma turma. Defina o nome, o ano letivo, a organização (unidocente ou por disciplina), o turno e a série (nível e ano). Com ajustes por série no perfil do ano, a série é obrigatória; com o perfil travado, só é possível trocar a série dentro da mesma faixa de ajuste. Após criar, vincule os professores e as disciplinas.

## Vínculo de disciplinas

Em turmas organizadas por disciplina, cada disciplina deve ter um professor responsável vinculado. Use a seção **Vínculos** na turma para adicionar ou remover vínculos de professor por disciplina.

## Perfis de usuário

Os perfis determinam o que cada usuário pode ver e fazer:
- **Professor**: acessa apenas as turmas e disciplinas às quais está vinculado
- **Coordenação**: acessa todas as turmas e pode gerenciar configurações pedagógicas
- **Administrador**: acesso total, incluindo configurações do sistema e logs de auditoria
- **Instrutor**: acessa apenas as atividades de contraturno pelas quais é responsável

## Cadastro de usuários

Toque em **Novo usuário** para criar uma conta. Defina o nome, e-mail e perfil. O usuário recebe um e-mail com instruções para definir a senha no primeiro acesso.

## Logs de auditoria

A seção de auditoria registra todas as alterações sensíveis: chamadas modificadas, avaliações alteradas, exportações de boletim e acessos a arquivos. Somente administradores têm acesso.

## Dicas de uso

- Configure o perfil de avaliação antes da primeira avaliação do ano: depois disso, a estrutura trava e só os itens de política mudam.
- Desative usuários que saíram da escola em vez de excluí-los, para preservar o histórico.
- Faça backup do banco de dados antes de alterações estruturais nas turmas.
