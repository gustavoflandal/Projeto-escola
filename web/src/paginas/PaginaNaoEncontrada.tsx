import { Link } from 'react-router-dom';
import { MolduraAcesso } from '../componentes/layout/MolduraAcesso';
import { Marca } from '../componentes/layout/Marca';

export function PaginaNaoEncontrada() {
  return (
    <MolduraAcesso>
      <Marca largura={220} className="moldura-acesso__marca" />
      <h1>Página não encontrada</h1>
      <p className="moldura-acesso__texto">O endereço não existe ou não está disponível.</p>
      <Link to="/" className="moldura-acesso__link">
        Ir para o painel
      </Link>
    </MolduraAcesso>
  );
}
