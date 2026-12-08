import type { Modalidade } from '../../../api/notas';
import { Campo, CaixaMarcacao } from '../../../componentes/formulario/Campo';
import { GrupoOpcoes } from '../../../componentes/formulario/GrupoOpcoes';
import {
  DESCRICAO_MODALIDADE,
  ROTULO_MODALIDADE,
  T_PERFIL_MODALIDADES as TM,
} from '../../modalidade/textos';
import { ajudaDoCampo } from './ajudaDoCampo';
import { idDoCampo, type ModalidadesForm } from './formulario';
import { ErroDeItem, MarcaTravado } from './Partes';

const TODAS: readonly Modalidade[] = ['objetivos', 'notas', 'mista'];

interface Props {
  valor: ModalidadesForm;
  aoMudar: (novo: ModalidadesForm) => void;
  erros: Record<string, string | undefined>;
  /** A modalidade padrão é estrutural: trava no primeiro lançamento do ano (contrato M9, 3.13). */
  padraoTravado: boolean;
}

/** Seção "Modalidades" do perfil (M9a, 10.5): permitidas, padrão e pesos padrão da mista. */
export function SecaoModalidades({ valor, aoMudar, erros, padraoTravado }: Props) {
  function alternar(m: Modalidade, marcado: boolean) {
    const permitidas = marcado
      ? TODAS.filter((x) => x === m || valor.permitidas.includes(x))
      : valor.permitidas.filter((x) => x !== m);
    // Se a padrão saiu das permitidas, o servidor recusa (DADOS_INVALIDOS): a tela só repassa.
    aoMudar({ ...valor, permitidas });
  }
  const opcoesPadrao = TODAS.filter((m) => valor.permitidas.includes(m)).map((m) => ({
    valor: m,
    titulo: ROTULO_MODALIDADE[m],
    descricao: DESCRICAO_MODALIDADE[m],
  }));

  return (
    <section className="cartao" aria-labelledby="perfil-sec-modalidades">
      <h3 id="perfil-sec-modalidades">{TM.secao}</h3>
      <fieldset className="grupo-opcoes">
        <legend className="grupo-opcoes__legenda">{TM.permitidas}</legend>
        <p className="campo__ajuda">{TM.permitidasAjuda}</p>
        {TODAS.map((m) => (
          <CaixaMarcacao
            key={m}
            id={idDoCampo(`modalidades.permitidas.${m}`)}
            rotulo={ROTULO_MODALIDADE[m]}
            marcado={valor.permitidas.includes(m)}
            aoMudar={(marcado) => alternar(m, marcado)}
          />
        ))}
        <ErroDeItem caminho="modalidades.permitidas" erro={erros['modalidades.permitidas']} />
      </fieldset>

      <GrupoOpcoes
        id={idDoCampo('modalidades.padrao')}
        legenda={TM.padrao}
        nome="perfil-modalidade-padrao"
        valor={valor.padrao}
        opcoes={opcoesPadrao}
        aoMudar={(padrao) => aoMudar({ ...valor, padrao })}
        erro={erros['modalidades.padrao']}
        desabilitado={padraoTravado}
        nota={padraoTravado ? <MarcaTravado /> : TM.padraoAjuda}
      />

      <div className="formulario__grade">
        <Campo
          id={idDoCampo('modalidades.pesosMista')}
          rotulo={TM.pesoObjetivos}
          tipo="text"
          modoEntrada="decimal"
          valor={valor.pesoObjetivos}
          aoMudar={(pesoObjetivos) => aoMudar({ ...valor, pesoObjetivos })}
          erro={erros['modalidades.pesosMista']}
          ajuda={ajudaDoCampo(false, TM.pesosAjuda)}
          obrigatorio
        />
        <Campo
          id={idDoCampo('modalidades.pesosMista.notas')}
          rotulo={TM.pesoNotas}
          tipo="text"
          modoEntrada="decimal"
          valor={valor.pesoNotas}
          aoMudar={(pesoNotas) => aoMudar({ ...valor, pesoNotas })}
          invalido={!!erros['modalidades.pesosMista']}
          obrigatorio
        />
      </div>
    </section>
  );
}
