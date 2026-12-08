# 08 · Protótipo do coletor, antes de fechar a tecnologia

Obrigatório antes do `MT3`, como a C-22 do Comunica exigiu para o APK das famílias.

```
Monte um protótipo do coletor de ponto e valide em aparelho real, antes de
qualquer decisão definitiva sobre a tecnologia (T-05).

Base: docs/projeto-ponto/02-especificacao/especificacao-apk-coletor.md, seções 2 e 7.

Valide, e registre o resultado de cada item com evidência:
1. instalação por link, com o alerta de fonte desconhecida do Android;
2. registro com rede e sem rede, e sincronização quando a rede volta;
3. fila sobrevivendo a fechar o aplicativo, matar o processo e reiniciar o aparelho;
4. localização no instante do registro, com permissão concedida e negada;
5. fixação de tela no modo totem, em tablet barato;
6. reconhecimento facial no próprio aparelho: tempo de resposta e comportamento com
   luz ruim e contraluz;
7. consumo de bateria do totem ligado oito horas;
8. tudo acima num aparelho antigo e barato, porque é o que a escola compra.

Escreva o resultado em docs/qualidade/revisoes/<AAAA-MM-DD>-ponto-prototipo-coletor.md,
com a recomendação final: casca web ou casca nativa, e por quê. Se a fila offline
ou a fixação de tela falharem, a casca nativa passa a ser a etapa 1, e o MT3 muda.
```
