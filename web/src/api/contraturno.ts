// Cliente tipado das rotas do marco M3b (contraturno). Todas autenticadas.
import { requisitar } from './cliente';
import type {
  Atividade,
  CriarAtividadeReq,
  CriarInscricaoReq,
  CriarMatriculaReq,
  EncontroContraturno,
  InscricaoContraturno,
  ItemPresencaReq,
  MatriculaContraturno,
  ParticipanteContraturno,
  PresencaContraturno,
} from './tipos';

const enc = (v: string) => encodeURIComponent(v);

export const listarAtividades = () =>
  requisitar<{ atividades: Atividade[] }>('GET', '/contraturno/atividades');

export const criarAtividade = (dados: CriarAtividadeReq) =>
  requisitar<Atividade>('POST', '/contraturno/atividades', dados);

export const desativarAtividade = (id: string) =>
  requisitar<undefined>('DELETE', `/contraturno/atividades/${enc(id)}`);

export const reativarAtividade = (id: string) =>
  requisitar<undefined>('PATCH', `/contraturno/atividades/${enc(id)}/reativar`);

export const excluirAtividade = (id: string) =>
  requisitar<undefined>('DELETE', `/contraturno/atividades/${enc(id)}/permanente`);

export const listarParticipantes = (atividadeId: string) =>
  requisitar<{ participantes: ParticipanteContraturno[] }>(
    'GET',
    `/contraturno/atividades/${enc(atividadeId)}/participantes`,
  );

export const listarEncontros = (atividadeId: string) =>
  requisitar<{ encontros: EncontroContraturno[] }>(
    'GET',
    `/contraturno/atividades/${enc(atividadeId)}/encontros`,
  );

export const listarPresencas = (atividadeId: string, encontroId: string) =>
  requisitar<{ presencas: PresencaContraturno[] }>(
    'GET',
    `/contraturno/atividades/${enc(atividadeId)}/encontros/${enc(encontroId)}`,
  );

export const gravarPresencas = (atividadeId: string, data: string, presencas: ItemPresencaReq[]) =>
  requisitar<undefined>(
    'PUT',
    `/contraturno/atividades/${enc(atividadeId)}/encontros/${enc(data)}/presencas`,
    { presencas },
  );

export const listarMatriculas = () =>
  requisitar<{ matriculas: MatriculaContraturno[] }>('GET', '/contraturno/matriculas');

export const criarMatricula = (dados: CriarMatriculaReq) =>
  requisitar<MatriculaContraturno>('POST', '/contraturno/matriculas', dados);

export const encerrarMatricula = (id: string) =>
  requisitar<undefined>('DELETE', `/contraturno/matriculas/${enc(id)}`);

export const criarInscricao = (dados: CriarInscricaoReq) =>
  requisitar<InscricaoContraturno>('POST', '/contraturno/inscricoes', dados);

export const encerrarInscricao = (id: string) =>
  requisitar<undefined>('DELETE', `/contraturno/inscricoes/${enc(id)}`);
