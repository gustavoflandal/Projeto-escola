// Hook de gerenciamento de anexos (M4). RF-ANX-01 a RF-ANX-05.
// Padrão de carregamento derivado, sem setState síncrono em useEffect (ver useRecurso.ts).
import { useCallback, useEffect, useState } from 'react';
import { BASE_API, obterCsrf } from '../api/cliente';
import { MENSAGENS_M4 } from '../api/erros';
import type { Anexo, ListaAnexos, TipoVinculoAnexo } from '../api/tipos';

export type { TipoVinculoAnexo };

/** Estado de um upload individual, indexado por chave temporária. */
export interface EstadoUpload {
  progresso: number;
  erro: string | null;
}

export type UploadsAtivos = Record<string, EstadoUpload>;

export interface ResultadoUseAnexos {
  anexos: Anexo[];
  carregando: boolean;
  erro: string | null;
  uploadsAtivos: UploadsAtivos;
  carregar: () => void;
  upload: (arquivo: File, categoria: string) => void;
  excluir: (id: string) => Promise<void>;
}

/**
 * Retorna o segmento de URL antes de "/anexos".
 * Para 'conteudo_aula', vinculoId deve ser "{turmaId}:{data}:{ordem}".
 */
function nomeCaminho(tipoVinculo: TipoVinculoAnexo, vinculoId: string): string {
  if (tipoVinculo === 'conteudo_aula') {
    const partes = vinculoId.split(':');
    const turmaId = partes[0] ?? '';
    const data = partes[1] ?? '';
    const ordem = partes[2] ?? '';
    return `turmas/${turmaId}/conteudos/${data}/aulas/${ordem}`;
  }
  const prefixo = tipoVinculo === 'objetivo_turma' ? 'objetivos' : 'turmas';
  return `${prefixo}/${vinculoId}`;
}

function mensagemDeErroStatus(status: number, responseText: string): string {
  try {
    const dados = JSON.parse(responseText) as { erro?: { codigo?: string; mensagem?: string } };
    const codigo = dados.erro?.codigo ?? '';
    const mensagem = dados.erro?.mensagem ?? '';
    if (mensagem) return mensagem;
    if (codigo && MENSAGENS_M4[codigo]) return MENSAGENS_M4[codigo] ?? '';
    return `Erro no envio (código ${status}).`;
  } catch {
    return `Erro no envio (código ${status}).`;
  }
}

interface Resultado {
  versao: number;
  anexos: Anexo[];
  erro: string | null;
}

/**
 * Gerencia a lista de anexos de um vínculo (objetivo_turma ou turma).
 * Upload via XMLHttpRequest para ter eventos de progresso.
 * Exclusão com atualização otimista.
 */
export function useAnexos(
  tipoVinculo: TipoVinculoAnexo,
  vinculoId: string,
): ResultadoUseAnexos {
  const [versao, setVersao] = useState(0);
  const [resultado, setResultado] = useState<Resultado | null>(null);
  const [uploadsAtivos, setUploadsAtivos] = useState<UploadsAtivos>({});

  // `carregando` é derivado: verdadeiro enquanto não há resultado para a versão atual.
  const carregando = vinculoId !== '' && (resultado === null || resultado.versao !== versao);
  const erro = resultado?.versao === versao ? resultado.erro : null;
  const anexos = resultado?.versao === versao ? resultado.anexos : [];

  /** Força uma nova busca incrementando a versão. */
  const carregar = useCallback(() => setVersao((v) => v + 1), []);

  useEffect(() => {
    if (!vinculoId) return undefined;

    let ativo = true;
    const url = `${BASE_API}/${nomeCaminho(tipoVinculo, vinculoId)}/anexos`;

    fetch(url, { credentials: 'same-origin' })
      .then(async (res) => {
        if (!res.ok) {
          const texto = await res.text();
          throw new Error(mensagemDeErroStatus(res.status, texto));
        }
        return res.json() as Promise<ListaAnexos>;
      })
      .then((dados) => {
        if (ativo) {
          setResultado({
            versao,
            anexos: Array.isArray(dados.anexos) ? dados.anexos : [],
            erro: null,
          });
        }
      })
      .catch((e: unknown) => {
        if (ativo) {
          setResultado({
            versao,
            anexos: [],
            erro: e instanceof Error ? e.message : 'Erro ao carregar anexos.',
          });
        }
      });

    return () => {
      ativo = false;
    };
  }, [tipoVinculo, vinculoId, versao]);

  function upload(arquivo: File, categoria: string): void {
    const uploadId = `upload-${Date.now()}-${Math.random().toString(36).slice(2)}`;

    setUploadsAtivos((prev) => ({
      ...prev,
      [uploadId]: { progresso: 0, erro: null },
    }));

    const xhr = new XMLHttpRequest();

    xhr.upload.onprogress = (e: ProgressEvent) => {
      if (e.lengthComputable) {
        setUploadsAtivos((prev) => ({
          ...prev,
          [uploadId]: { progresso: Math.round((e.loaded / e.total) * 100), erro: null },
        }));
      }
    };

    xhr.onload = () => {
      if (xhr.status === 201) {
        try {
          const novoAnexo = JSON.parse(xhr.responseText) as Anexo;
          // Adiciona ao resultado atual preservando a versão.
          setResultado((prev) =>
            prev
              ? { ...prev, anexos: [...prev.anexos, novoAnexo] }
              : { versao, anexos: [novoAnexo], erro: null },
          );
        } catch {
          // Resposta malformada: força recarga.
          carregar();
        }
        // Remove o upload da lista de ativos usando uma cópia imutável.
        setUploadsAtivos((prev) => {
          const copia: UploadsAtivos = {};
          Object.entries(prev).forEach(([k, v]) => {
            if (k !== uploadId) copia[k] = v;
          });
          return copia;
        });
      } else {
        const mensagem = mensagemDeErroStatus(xhr.status, xhr.responseText);
        setUploadsAtivos((prev) => ({
          ...prev,
          [uploadId]: { progresso: 0, erro: mensagem },
        }));
      }
    };

    xhr.onerror = () => {
      setUploadsAtivos((prev) => ({
        ...prev,
        [uploadId]: { progresso: 0, erro: 'Falha na conexão ao enviar o arquivo.' },
      }));
    };

    xhr.open('POST', `${BASE_API}/${nomeCaminho(tipoVinculo, vinculoId)}/anexos`);
    const csrf = obterCsrf();
    if (csrf) xhr.setRequestHeader('X-CSRF-Token', csrf);

    const fd = new FormData();
    fd.append('arquivo', arquivo);
    fd.append('categoria', categoria);
    xhr.send(fd);
  }

  const excluir = useCallback(
    async (id: string) => {
      // Atualização otimista: remove da lista imediatamente.
      setResultado((prev) =>
        prev ? { ...prev, anexos: prev.anexos.filter((a) => a.id !== id) } : prev,
      );
      try {
        const res = await fetch(`${BASE_API}/anexos/${id}`, {
          method: 'DELETE',
          credentials: 'same-origin',
          headers: { 'X-CSRF-Token': obterCsrf() ?? '' },
        });
        if (!res.ok) carregar();
      } catch {
        carregar();
      }
    },
    [carregar],
  );

  return { anexos, carregando, erro, uploadsAtivos, carregar, upload, excluir };
}
