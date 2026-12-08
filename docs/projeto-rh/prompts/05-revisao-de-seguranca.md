# 05 · Revisão de segurança do módulo de RH

Obrigatória ao fim do MP0, do MP3 e do MP4.

```
Acione o agente `seguranca-lgpd` para revisar o marco <MPn> do módulo de RH.

Base: docs/projeto-rh/03-arquitetura/seguranca-e-lgpd.md e a skill
`checklist-autorizacao`.

Verifique, com evidência de código ou de teste para cada item:
1. Toda rota do módulo exige papel, e responde 404 (não 403) fora do alcance.
2. Papel limitado por lotação filtra no SQL, não só no serviço.
3. Remuneração e desempenho não são serializados para quem não tem papel.
4. Nenhuma rota /meu/ aceita identificador de funcionário vindo do cliente.
5. `permissao_aula` concede uma aula, com data e expiração, e nada além.
6. Nenhum campo guarda diagnóstico, CID ou descrição clínica.
7. Documento sensível não guarda teor, salvo configuração explícita do tipo.
8. Nenhum anexo é servido por caminho direto.
9. Leitura de documento sensível e de remuneração vai para a cadeia `acesso`.
10. As entradas do mínimo obrigatório da RNP-19 não podem ser desligadas por
    configuração.
11. Com o módulo desligado, nenhuma rota do módulo responde nada além de 404.
12. A sessão da família é recusada em todas as rotas do módulo.
13. O documento de identificação está cifrado em repouso e não aparece em lista.
14. Exportação exige papel, leva marca de confidencialidade e registra os
    funcionários exportados.

Registre em docs/qualidade/revisoes/<AAAA-MM-DD>-rh-<mpn>.md, com cada achado
numerado, a gravidade e a resolução. Achado de gravidade alta impede fechar o marco.
```
