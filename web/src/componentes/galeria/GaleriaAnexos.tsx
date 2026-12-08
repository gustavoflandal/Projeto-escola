// Galeria de anexos (M4). RF-ANX-01 a RF-ANX-05.
// Alvo de toque mínimo: 44 × 44 px (regra 10 do CLAUDE.md).
// A cor nunca carrega sozinha o significado.
import { useCallback, useEffect, useRef, useState, type DragEvent, type ChangeEvent } from 'react';
import { BASE_API } from '../../api/cliente';
import type { Anexo, TipoVinculoAnexo } from '../../api/tipos';
import { useSessao } from '../../sessao/useSessao';
import { useAnexos } from '../../hooks/useAnexos';
import './GaleriaAnexos.css';

export interface GaleriaAnexosProps {
  tipoVinculo: TipoVinculoAnexo;
  vinculoId: string;
  somenteLeitura?: boolean;
  categoriasPadrao?: string;
}

const CATEGORIAS_OBJETIVO: ReadonlyArray<{ valor: string; rotulo: string }> = [
  { valor: 'evidencia', rotulo: 'Evidência' },
  { valor: 'geral', rotulo: 'Geral' },
];

const CATEGORIAS_TURMA: ReadonlyArray<{ valor: string; rotulo: string }> = [
  { valor: 'calendario', rotulo: 'Calendário' },
  { valor: 'cronograma', rotulo: 'Cronograma' },
  { valor: 'geral', rotulo: 'Geral' },
];

function truncar(nome: string, max = 40): string {
  return nome.length > max ? nome.slice(0, max - 1) + '…' : nome;
}

function formatarData(iso: string): string {
  return new Intl.DateTimeFormat('pt-BR', {
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
  }).format(new Date(iso));
}

function ehImagem(mimeType: string): boolean {
  return mimeType.startsWith('image/');
}

/** Ícone inline SVG para PDF. */
function IconePdf() {
  return (
    <svg
      viewBox="0 0 48 48"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      aria-hidden="true"
      focusable="false"
    >
      <rect x="8" y="4" width="26" height="34" rx="2" fill="currentColor" opacity="0.15" />
      <path
        d="M8 6a2 2 0 0 1 2-2h18l12 12v26a2 2 0 0 1-2 2H10a2 2 0 0 1-2-2V6Z"
        stroke="currentColor"
        strokeWidth="2"
        fill="none"
      />
      <path d="M28 4v10h12" stroke="currentColor" strokeWidth="2" fill="none" />
      <text x="14" y="36" fontSize="10" fontWeight="bold" fill="currentColor">
        PDF
      </text>
    </svg>
  );
}

/** Ícone inline SVG para DOCX e outros documentos. */
function IconeDoc() {
  return (
    <svg
      viewBox="0 0 48 48"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      aria-hidden="true"
      focusable="false"
    >
      <path
        d="M8 6a2 2 0 0 1 2-2h18l12 12v26a2 2 0 0 1-2 2H10a2 2 0 0 1-2-2V6Z"
        stroke="currentColor"
        strokeWidth="2"
        fill="none"
      />
      <path d="M28 4v10h12" stroke="currentColor" strokeWidth="2" fill="none" />
      <line x1="14" y1="26" x2="34" y2="26" stroke="currentColor" strokeWidth="2" />
      <line x1="14" y1="32" x2="28" y2="32" stroke="currentColor" strokeWidth="2" />
    </svg>
  );
}

function iconeParaMime(mimeType: string) {
  if (mimeType === 'application/pdf') return <IconePdf />;
  return <IconeDoc />;
}

// ---------- Lightbox ----------

interface LightboxProps {
  anexo: Anexo;
  imagens: Anexo[];
  aoFechar: () => void;
  aoNavegar: (anexo: Anexo) => void;
}

function Lightbox({ anexo, imagens, aoFechar, aoNavegar }: LightboxProps) {
  const refDialog = useRef<HTMLDialogElement>(null);
  const idxAtual = imagens.findIndex((a) => a.id === anexo.id);
  const temAnterior = idxAtual > 0;
  const temProximo = idxAtual < imagens.length - 1;
  const eImagem = ehImagem(anexo.mimeType);

  useEffect(() => {
    const el = refDialog.current;
    if (!el) return;
    if (typeof el.showModal === 'function') {
      try {
        el.showModal();
      } catch {
        el.setAttribute('open', '');
      }
    } else {
      el.setAttribute('open', '');
    }
    return () => {
      if (typeof el.close === 'function') {
        try {
          el.close();
        } catch {
          el.removeAttribute('open');
        }
      } else {
        el.removeAttribute('open');
      }
    };
  }, []);

  // Fechar ao pressionar Escape (o dialog nativo já faz isso; aqui garantimos o estado React).
  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      if (e.key === 'Escape') aoFechar();
      if (e.key === 'ArrowLeft' && temAnterior) {
        const img = imagens[idxAtual - 1];
        if (img) aoNavegar(img);
      }
      if (e.key === 'ArrowRight' && temProximo) {
        const img = imagens[idxAtual + 1];
        if (img) aoNavegar(img);
      }
    };
    document.addEventListener('keydown', onKeyDown);
    return () => document.removeEventListener('keydown', onKeyDown);
  }, [aoFechar, aoNavegar, imagens, idxAtual, temAnterior, temProximo]);

  return (
    <dialog
      ref={refDialog}
      className="galeria-lightbox"
      aria-label={`Visualizador: ${anexo.nomeOriginal}`}
      aria-modal="true"
      onClose={aoFechar}
      onClick={(e) => {
        // Fechar ao clicar no fundo (o target é o próprio dialog, não seu conteúdo)
        if (e.target === refDialog.current) aoFechar();
      }}
    >
      {/* Fundo clicável para fechar */}
      <div
        className="galeria-lightbox__fundo"
        role="presentation"
        onClick={aoFechar}
        aria-hidden="true"
      />

      <button
        type="button"
        className="galeria-lightbox__fechar"
        aria-label="Fechar visualizador"
        onClick={aoFechar}
      >
        ×
      </button>

      <div className="galeria-lightbox__conteudo">
        {eImagem ? (
          <img
            src={`${BASE_API}/anexos/${anexo.id}/conteudo`}
            alt={anexo.nomeOriginal}
            className="galeria-lightbox__imagem"
          />
        ) : (
          <a
            href={`${BASE_API}/anexos/${anexo.id}/conteudo`}
            target="_blank"
            rel="noreferrer"
            className="galeria-lightbox__doc-link"
          >
            Abrir em nova aba — {truncar(anexo.nomeOriginal)}
          </a>
        )}

        {imagens.length > 1 && (
          <div className="galeria-lightbox__nav">
            <button
              type="button"
              className="galeria-lightbox__btn-nav"
              aria-label="Imagem anterior"
              disabled={!temAnterior}
              onClick={() => {
                const img = imagens[idxAtual - 1];
                if (img) aoNavegar(img);
              }}
            >
              ←
            </button>
            <span aria-live="polite" aria-atomic="true">
              {idxAtual + 1} / {imagens.length}
            </span>
            <button
              type="button"
              className="galeria-lightbox__btn-nav"
              aria-label="Próxima imagem"
              disabled={!temProximo}
              onClick={() => {
                const img = imagens[idxAtual + 1];
                if (img) aoNavegar(img);
              }}
            >
              →
            </button>
          </div>
        )}

        <div className="galeria-lightbox__rodape">
          <span className="galeria-lightbox__nome">{truncar(anexo.nomeOriginal, 60)}</span>
          <span className="galeria-lightbox__autor">
            {anexo.criadoPor.nome} · {formatarData(anexo.criadoEm)}
          </span>
        </div>
      </div>
    </dialog>
  );
}

// ---------- Componente principal ----------

export function GaleriaAnexos({
  tipoVinculo,
  vinculoId,
  somenteLeitura = false,
  categoriasPadrao,
}: GaleriaAnexosProps) {
  const { usuario } = useSessao();
  const { anexos, carregando, erro, uploadsAtivos, upload, excluir } = useAnexos(
    tipoVinculo,
    vinculoId,
  );

  const [arrastando, setArrastando] = useState(false);
  const [lightboxAnexo, setLightboxAnexo] = useState<Anexo | null>(null);
  const [confirmarExcluirId, setConfirmarExcluirId] = useState<string | null>(null);

  const categorias =
    tipoVinculo === 'turma' ? CATEGORIAS_TURMA : CATEGORIAS_OBJETIVO;
  const categoriaInicial =
    categoriasPadrao ??
    (tipoVinculo === 'turma' ? 'geral' : 'evidencia');

  const [categoriaSelecionada, setCategoriaSelecionada] = useState(categoriaInicial);

  const refInput = useRef<HTMLInputElement>(null);

  const imagensParaLightbox = anexos.filter((a) => a.temMiniatura && ehImagem(a.mimeType));

  function podeExcluir(anexo: Anexo): boolean {
    if (!usuario) return false;
    return (
      anexo.criadoPor.id === usuario.id ||
      usuario.perfil === 'administrador' ||
      usuario.perfil === 'coordenacao'
    );
  }

  function aoSelecionarArquivo(e: ChangeEvent<HTMLInputElement>) {
    const arquivo = e.target.files?.[0];
    if (!arquivo) return;
    upload(arquivo, categoriaSelecionada);
    e.target.value = '';
  }

  const aoSoltarArquivo = useCallback(
    (e: DragEvent<HTMLDivElement>) => {
      e.preventDefault();
      setArrastando(false);
      const arquivo = e.dataTransfer.files[0];
      if (!arquivo) return;
      upload(arquivo, categoriaSelecionada);
    },
    [upload, categoriaSelecionada],
  );

  const aoArrastarSobre = useCallback((e: DragEvent<HTMLDivElement>) => {
    e.preventDefault();
    setArrastando(true);
  }, []);

  const aoSairDoArrastar = useCallback(() => {
    setArrastando(false);
  }, []);

  async function aoExcluir(id: string) {
    setConfirmarExcluirId(null);
    await excluir(id);
    if (lightboxAnexo?.id === id) setLightboxAnexo(null);
  }

  const uploadsComErro = Object.entries(uploadsAtivos).filter(([, u]) => u.erro !== null);
  const uploadsEmAndamento = Object.entries(uploadsAtivos).filter(([, u]) => u.erro === null);

  return (
    <div className="galeria">
      <div className="galeria__cabecalho">
        <h3 className="galeria__titulo">
          Anexos{' '}
          {anexos.length > 0 && (
            <span aria-label={`${anexos.length} ${anexos.length === 1 ? 'anexo' : 'anexos'}`}>
              ({anexos.length})
            </span>
          )}
        </h3>
      </div>

      {/* Área principal com drag-and-drop */}
      <div
        className={`galeria__area${arrastando && !somenteLeitura ? ' galeria__area--arrastando' : ''}`}
        onDragOver={somenteLeitura ? undefined : aoArrastarSobre}
        onDragLeave={somenteLeitura ? undefined : aoSairDoArrastar}
        onDrop={somenteLeitura ? undefined : aoSoltarArquivo}
      >
        {/* Estado de carregamento */}
        {carregando && (
          <p className="galeria__vazio" role="status">
            Carregando anexos…
          </p>
        )}

        {/* Erro de carregamento */}
        {!carregando && erro && (
          <p className="aviso aviso--erro" role="alert">
            {erro}
          </p>
        )}

        {/* Lista de anexos */}
        {!carregando && !erro && (
          <>
            {anexos.length === 0 && (
              <p className="galeria__vazio">Nenhum arquivo anexado.</p>
            )}

            {anexos.length > 0 && (
              <ul className="galeria__grade" aria-label="Arquivos anexados">
                {anexos.map((anexo) => (
                  <li key={anexo.id} className="galeria__item">
                    {/* Miniatura ou ícone */}
                    {anexo.temMiniatura && ehImagem(anexo.mimeType) ? (
                      <button
                        type="button"
                        className="galeria__miniatura-btn"
                        aria-label={`Visualizar ${anexo.nomeOriginal}`}
                        onClick={() => setLightboxAnexo(anexo)}
                      >
                        <img
                          src={`${BASE_API}/anexos/${anexo.id}/miniatura`}
                          alt={`Miniatura de ${anexo.nomeOriginal}`}
                          className="galeria__miniatura-img"
                          loading="lazy"
                        />
                      </button>
                    ) : (
                      <button
                        type="button"
                        className="galeria__miniatura-btn"
                        aria-label={`Visualizar ${anexo.nomeOriginal}`}
                        onClick={() => setLightboxAnexo(anexo)}
                      >
                        <div className="galeria__icone-doc">
                          {iconeParaMime(anexo.mimeType)}
                        </div>
                      </button>
                    )}

                    <div className="galeria__meta">
                      {ehImagem(anexo.mimeType) ? (
                        <button
                          type="button"
                          className="galeria__nome--link"
                          aria-label={`Visualizar arquivo ${anexo.nomeOriginal}`}
                          onClick={() => setLightboxAnexo(anexo)}
                        >
                          {truncar(anexo.nomeOriginal)}
                        </button>
                      ) : (
                        <a
                          href={`${BASE_API}/anexos/${anexo.id}/conteudo`}
                          target="_blank"
                          rel="noreferrer"
                          className="galeria__nome--link"
                          aria-label={`Abrir ${anexo.nomeOriginal} em nova aba`}
                        >
                          {truncar(anexo.nomeOriginal)}
                        </a>
                      )}
                      <span className="galeria__data">
                        {formatarData(anexo.criadoEm)} · {anexo.criadoPor.nome}
                      </span>
                    </div>

                    {!somenteLeitura && podeExcluir(anexo) && (
                      <div className="galeria__acoes">
                        {confirmarExcluirId === anexo.id ? (
                          <>
                            <button
                              type="button"
                              className="botao botao--secundario"
                              aria-label={`Confirmar exclusão de ${anexo.nomeOriginal}`}
                              onClick={() => void aoExcluir(anexo.id)}
                            >
                              Confirmar
                            </button>
                            <button
                              type="button"
                              className="botao botao--secundario"
                              onClick={() => setConfirmarExcluirId(null)}
                            >
                              Cancelar
                            </button>
                          </>
                        ) : (
                          <button
                            type="button"
                            className="botao botao--secundario"
                            aria-label={`Excluir ${anexo.nomeOriginal}`}
                            onClick={() => setConfirmarExcluirId(anexo.id)}
                          >
                            Excluir
                          </button>
                        )}
                      </div>
                    )}
                  </li>
                ))}
              </ul>
            )}
          </>
        )}

        {/* Progresso de uploads em andamento */}
        {uploadsEmAndamento.length > 0 && (
          <div className="galeria__uploads" aria-live="polite" aria-label="Envio em andamento">
            {uploadsEmAndamento.map(([id, u]) => (
              <div key={id} className="galeria__upload-item">
                <span className="galeria__upload-label">Enviando… {u.progresso}%</span>
                <div
                  className="galeria__progresso"
                  role="progressbar"
                  aria-valuemin={0}
                  aria-valuemax={100}
                  aria-valuenow={u.progresso}
                  aria-label="Progresso do envio"
                >
                  <div
                    className="galeria__progresso-barra"
                    style={{ width: `${u.progresso}%` }}
                  />
                </div>
              </div>
            ))}
          </div>
        )}

        {/* Erros de upload */}
        {uploadsComErro.length > 0 && (
          <div aria-live="assertive">
            {uploadsComErro.map(([id, u]) => (
              <p key={id} className="aviso aviso--erro" role="alert">
                {u.erro}
              </p>
            ))}
          </div>
        )}
      </div>

      {/* Controles de upload — fora da área de drag-and-drop, alinhados à direita */}
      {!somenteLeitura && (
        <div className="galeria__upload-area">
          <input
            ref={refInput}
            id={`upload-${vinculoId}`}
            type="file"
            className="galeria__input-arquivo"
            accept="image/jpeg,image/png,image/webp,image/gif,application/pdf,application/msword,application/vnd.openxmlformats-officedocument.wordprocessingml.document,application/vnd.ms-excel,application/vnd.openxmlformats-officedocument.spreadsheetml.sheet,application/vnd.ms-powerpoint,application/vnd.openxmlformats-officedocument.presentationml.presentation,.doc,.docx,.xls,.xlsx,.ppt,.pptx"
            aria-label="Selecionar arquivo para anexar"
            onChange={aoSelecionarArquivo}
          />

          {categorias.length > 1 && (
            <div className="campo">
              <label htmlFor={`categoria-${vinculoId}`} className="campo__rotulo">
                Categoria
              </label>
              <select
                id={`categoria-${vinculoId}`}
                className="campo__controle"
                value={categoriaSelecionada}
                onChange={(e) => setCategoriaSelecionada(e.target.value)}
              >
                {categorias.map((c) => (
                  <option key={c.valor} value={c.valor}>
                    {c.rotulo}
                  </option>
                ))}
              </select>
            </div>
          )}

          <button
            type="button"
            className="botao botao--secundario"
            onClick={() => refInput.current?.click()}
          >
            Adicionar arquivo
          </button>
        </div>
      )}

      {/* Lightbox */}
      {lightboxAnexo && (
        <Lightbox
          key={lightboxAnexo.id}
          anexo={lightboxAnexo}
          imagens={imagensParaLightbox}
          aoFechar={() => setLightboxAnexo(null)}
          aoNavegar={setLightboxAnexo}
        />
      )}
    </div>
  );
}
