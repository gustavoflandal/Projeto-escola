// Identidade de um objeto de dados da API: muda quando a tela recebe uma resposta nova.
// Serve de `key` para reiniciar formulários e grades com o estado inicial recém-carregado.
const ids = new WeakMap<object, number>();
let proximo = 0;

export function idDoObjeto(objeto: object): number {
  let id = ids.get(objeto);
  if (id === undefined) {
    proximo += 1;
    id = proximo;
    ids.set(objeto, id);
  }
  return id;
}
