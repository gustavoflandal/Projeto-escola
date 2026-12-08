# 06 · Revisão de segurança do módulo de Ponto

Obrigatória no `MT0`, `MT3` e `MT4`.

```
Acione o agente `seguranca-lgpd` para revisar o marco <MTn>.

Base: docs/projeto-ponto/03-arquitetura/seguranca-e-lgpd.md e a skill
`checklist-autorizacao`.

Verifique, com evidência de código ou de teste em cada item:
1. Marcação não pode ser alterada nem apagada por nenhuma rota, papel ou migração.
2. A cadeia de hash detecta remoção, inserção e troca de marcação.
3. A sessão do coletor e a credencial do totem só alcançam /api/v1/coletor/….
4. O totem não lista funcionário, não lê espelho e não devolve nome completo.
5. Revogar aparelho impede novas marcações e não apaga a fila pendente.
6. Nenhuma rota devolve coordenada fora do contexto da marcação; nenhuma devolve
   trajeto; a retenção curta da coordenada está implementada.
7. Negar localização, câmera ou notificação não impede registrar.
8. Nenhum modelo facial e nenhuma imagem de rosto chega ao servidor.
9. Consentimento de biometria registrado, revogável, com alternativa funcionando.
10. Nenhuma rota /meu/ aceita identificador de funcionário do cliente.
11. Papel limitado por lotação filtra no SQL, não só no serviço.
12. Competência fechada é imutável, inclusive por SQL da aplicação.
13. Exportação exige papel, leva marca de confidencialidade e registra os
    funcionários incluídos.
14. Leitura de espelho de terceiro e consulta de coordenada vão para a cadeia
    `acesso` da auditoria.
15. Com o módulo desligado, nenhuma rota do módulo responde algo diferente de 404.

Registre em docs/qualidade/revisoes/<AAAA-MM-DD>-ponto-<mtn>.md, com gravidade e
resolução de cada achado. Gravidade alta impede fechar o marco.
```
