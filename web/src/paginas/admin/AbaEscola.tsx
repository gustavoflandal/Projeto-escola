import { useRef, useState, type FormEvent } from 'react';
import { Link } from 'react-router-dom';
import { obterEscola, salvarEscola } from '../../api/estrutura';
import { mensagemDoErro } from '../../api/erros';
import type { Escola } from '../../api/tipos';
import { useRecurso } from '../../componentes/dados/useRecurso';
import { CaixaMarcacao, Campo } from '../../componentes/formulario/Campo';
import { AvisoErro, BotaoEnviar } from '../../componentes/formulario/Partes';
import { useFormulario, type ErrosCampos } from '../../componentes/formulario/useFormulario';
import { EstadoDados } from './EstadoDados';
import { TEXTOS_ESCOLA } from './textosM8';

type CampoEscola = 'nome' | 'cnpj' | 'endereco' | 'permitirAulaExtra';

const CAMPOS: Record<CampoEscola, string> = {
  nome: 'escola-nome',
  cnpj: 'escola-cnpj',
  endereco: 'escola-endereco',
  permitirAulaExtra: 'escola-aula-extra',
};

/** D-25: os dois comportamentos da aula extra, em linguagem de quem dá aula. */
const AULA_EXTRA_LIGADA =
  'O professor pode criar, no próprio dia, uma aula extra de reposição ou troca, fora da grade horária, e lançar a chamada e o conteúdo dela.';
const AULA_EXTRA_DESLIGADA =
  'A chamada mostra só as aulas da grade horária. Se uma aula mudar de dia ou de horário, a coordenação ajusta a grade.';

/** Aba Escola (H-101): dados e parâmetros da escola. */
export function AbaEscola({ somenteLeitura }: { somenteLeitura: boolean }) {
  const recurso = useRecurso('escola', obterEscola);
  const escola = recurso.dados;

  return (
    <section className="secao" aria-labelledby="titulo-escola">
      <h2 id="titulo-escola">Escola</h2>
      <p className="admin-apoio">
        {TEXTOS_ESCOLA.paramsMoramNoPerfil}{' '}
        <Link to="?aba=perfil-avaliacao">{TEXTOS_ESCOLA.irParaPerfil}</Link>
      </p>
      <EstadoDados
        carregando={recurso.carregando}
        erro={recurso.erro ? mensagemDoErro(recurso.erro) : null}
        aoTentarDeNovo={recurso.recarregar}
        vazio={!escola}
        textoVazio="Os dados da escola não estão disponíveis no momento."
      />
      {escola &&
        (somenteLeitura ? (
          <LeituraEscola escola={escola} />
        ) : (
          <FormEscola key={escola.id} escola={escola} aoSalvar={recurso.substituir} />
        ))}
    </section>
  );
}

function LeituraEscola({ escola }: { escola: Escola }) {
  return (
    <dl className="definicoes cartao">
      <dt>Nome</dt>
      <dd>{escola.nome || '—'}</dd>
      <dt>CNPJ</dt>
      <dd>{escola.cnpj || '—'}</dd>
      <dt>Endereço</dt>
      <dd>{escola.endereco || '—'}</dd>
      <dt>Aula extra fora da grade horária</dt>
      <dd>
        <strong>{escola.permitirAulaExtra === true ? 'Permitida' : 'Não permitida'}</strong>
        <br />
        <span className="texto-secundario">
          {escola.permitirAulaExtra === true ? AULA_EXTRA_LIGADA : AULA_EXTRA_DESLIGADA}
        </span>
      </dd>
    </dl>
  );
}

function FormEscola({ escola, aoSalvar }: { escola: Escola; aoSalvar: (e: Escola) => void }) {
  const f = useFormulario<CampoEscola>(CAMPOS);
  const [nome, setNome] = useState(escola.nome);
  const [cnpj, setCnpj] = useState(escola.cnpj ?? '');
  const [endereco, setEndereco] = useState(escola.endereco ?? '');
  const [aulaExtra, setAulaExtra] = useState(escola.permitirAulaExtra === true);
  const [salvo, setSalvo] = useState(false);
  const refStatus = useRef<HTMLParagraphElement>(null);

  function validar(): ErrosCampos<CampoEscola> {
    const erros: ErrosCampos<CampoEscola> = {};
    if (nome.trim() === '') erros.nome = 'Informe o nome da escola.';
    return erros;
  }

  async function aoEnviar(evento: FormEvent) {
    setSalvo(false);
    const ok = await f.enviar(evento, {
      validar,
      acao: async () => {
        const atualizada = await salvarEscola({
          nome: nome.trim(),
          cnpj: cnpj.trim(),
          endereco: endereco.trim(),
          permitirAulaExtra: aulaExtra,
        });
        aoSalvar(atualizada);
      },
    });
    if (ok) {
      setSalvo(true);
      refStatus.current?.focus();
    }
  }

  return (
    <form className="formulario cartao" onSubmit={(e) => void aoEnviar(e)} noValidate>
      {f.geral && <AvisoErro id={f.idGeral}>{f.geral}</AvisoErro>}
      <div className="formulario__grade">
        <Campo
          id="escola-nome"
          rotulo="Nome da escola"
          tipo="text"
          valor={nome}
          aoMudar={setNome}
          erro={f.erros.nome}
          obrigatorio
        />
        <Campo
          id="escola-cnpj"
          rotulo="CNPJ"
          tipo="text"
          modoEntrada="numeric"
          valor={cnpj}
          aoMudar={setCnpj}
          erro={f.erros.cnpj}
        />
        <Campo
          id="escola-endereco"
          rotulo="Endereço"
          tipo="text"
          valor={endereco}
          aoMudar={setEndereco}
          erro={f.erros.endereco}
          className="formulario__largo"
        />
      </div>

      <CaixaMarcacao
        id="escola-aula-extra"
        rotulo="Permitir aula extra fora da grade horária"
        marcado={aulaExtra}
        aoMudar={setAulaExtra}
        erro={f.erros.permitirAulaExtra}
        ajuda={
          <>
            <strong>Marcado:</strong> {AULA_EXTRA_LIGADA}
            <br />
            <strong>Desmarcado:</strong> {AULA_EXTRA_DESLIGADA}
          </>
        }
      />

      <div className="formulario__rodape acoes--fim">
        <p
          ref={refStatus}
          role="status"
          tabIndex={-1}
          className={salvo ? 'texto-forte' : undefined}
        >
          {salvo ? 'Dados da escola salvos.' : ''}
        </p>
        <BotaoEnviar enviando={f.enviando} texto="Salvar" textoEnviando="Salvando…" />
      </div>
    </form>
  );
}
