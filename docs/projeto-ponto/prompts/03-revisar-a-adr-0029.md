# 03 · Revisar a ADR-0029 antes de qualquer código

```
Acione o agente `arquiteto` e, em seguida, o `seguranca-lgpd`.

Objeto: docs/projeto-ponto/03-arquitetura/adr-0029-ponto-modulo-do-alcance.md, com
arquitetura.md, modelo-de-dados.md, api.md, seguranca-e-lgpd.md e
sincronismo-com-o-rh.md como apoio.

Quero, de cada agente, uma revisão escrita que responda:

1. A imutabilidade da marcação está garantida em todos os caminhos — serviço,
   repositório, migração, importação e suporte? Encontre um caminho que a furaria.
2. O NSR e a cadeia de hash aguentam 60 marcações em 60 segundos numa instância?
   Cadeia por escola ou por aparelho (T-17)? Proponha a medição.
3. A coordenada fora do hash permite apagá-la sem enfraquecer a prova? Isso tem
   algum efeito indesejado na verificação de integridade?
4. O escopo do coletor e do papel `ponto_totem` falha fechado em toda rota?
   Proponha o teste que percorre o roteador.
5. A fronteira com o RH tem algum fato com dois donos, ou alguma escrita cruzada?
6. Como o motor de auditoria registra o autor quando o autor é um aparelho?
7. A fila offline pode perder ou duplicar marcação em algum cenário real
   (troca de celular, reinstalação, aparelho revogado com fila pendente)?
8. O desenho da biometria (modelo só no aparelho) resiste a perda ou roubo do
   tablet? O que falta?
9. Os itens "em aberto" da ADR estão completos?

Registre em docs/qualidade/revisoes/<AAAA-MM-DD>-ponto-adr-0029.md, com cada achado
numerado e a resolução proposta. Não escreva código.
```
