import { useTema } from '../../tema/useTema';

interface Props {
  variante?: 'horizontal' | 'simbolo';
  largura: number;
  className?: string;
}

/** Logotipo do Alcance. SVG em <img> não herda currentColor: a troca de tema troca o arquivo. */
export function Marca({ variante = 'horizontal', largura, className }: Props) {
  const { efetivo } = useTema();
  const proporcao = variante === 'horizontal' ? 64 / 268 : 1;
  return (
    <img
      className={className}
      src={`/marca/alcance-${variante}-${efetivo}.svg`}
      alt="Alcance"
      width={largura}
      height={Math.round(largura * proporcao)}
    />
  );
}
