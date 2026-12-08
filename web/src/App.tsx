import { Route, Routes } from 'react-router-dom';
import { ProvedorTema } from './tema/ProvedorTema';
import { ProvedorSessao } from './sessao/ProvedorSessao';
import { AjudaProvider } from './componentes/ajuda/AjudaContexto';
import { PainelAjuda } from './componentes/ajuda/PainelAjuda';
import { RotaProtegida } from './sessao/RotaProtegida';
import { LayoutAutenticado } from './componentes/layout/LayoutAutenticado';
import { PaginaEntrar } from './paginas/entrar/PaginaEntrar';
import { PaginaTrocarSenha } from './paginas/senha/PaginaTrocarSenha';
import { PaginaRecuperarSenha } from './paginas/senha/PaginaRecuperarSenha';
import { PaginaRedefinirSenha } from './paginas/senha/PaginaRedefinirSenha';
import { PaginaPainel } from './paginas/painel/PaginaPainel';
import { PaginaAdmin } from './paginas/admin/PaginaAdmin';
import { PaginaAlunos } from './paginas/alunos/PaginaAlunos';
import { PaginaCalendario } from './paginas/calendario/PaginaCalendario';
import { PaginaChamada } from './paginas/chamada/PaginaChamada';
import { PaginaGradeMensal } from './paginas/chamada/PaginaGradeMensal';
import { PaginaConteudo } from './paginas/conteudo/PaginaConteudo';
import { PaginaGradeHoraria } from './paginas/gradeHoraria/PaginaGradeHoraria';
import { PaginaObjetivos } from './paginas/objetivos/PaginaObjetivos';
import { PaginaAvaliacao } from './paginas/avaliacao/PaginaAvaliacao';
import { PaginaModalidade } from './paginas/modalidade/PaginaModalidade';
import { PaginaNotas } from './paginas/notas/PaginaNotas';
import { PaginaInstrumentos } from './paginas/instrumentos/PaginaInstrumentos';
import { PaginaAmostraEstados } from './paginas/amostra/PaginaAmostraEstados';
import { AnexosTurma } from './paginas/turma/AnexosTurma';
import { QuadroMedias } from './paginas/quadro/QuadroMedias';
import { Boletim } from './paginas/boletim/Boletim';
import { PaginaNaoEncontrada } from './paginas/PaginaNaoEncontrada';
import { PaginaAtividades } from './paginas/contraturno/PaginaAtividades';
import { PaginaPresencaEncontro } from './paginas/contraturno/PaginaPresencaEncontro';
import { PaginaMatriculas } from './paginas/contraturno/PaginaMatriculas';
import { PaginaAuditoria, PaginaDetalheAuditoria } from './paginas/auditoria/PaginaAuditoria';
import { PaginaPerformance } from './paginas/painel-performance/PaginaPerformance';
import { PaginaAplicarConteudo } from './paginas/painel/PaginaAplicarConteudo';

export function App() {
  return (
    <ProvedorTema>
      <ProvedorSessao>
        <Rotas />
      </ProvedorSessao>
    </ProvedorTema>
  );
}

export function Rotas() {
  return (
    <Routes>
      <Route path="/entrar" element={<PaginaEntrar />} />
      <Route path="/recuperar-senha" element={<PaginaRecuperarSenha />} />
      <Route path="/redefinir-senha" element={<PaginaRedefinirSenha />} />
      <Route path="/amostra-estados" element={<PaginaAmostraEstados />} />

      <Route element={<RotaProtegida permitirTrocaPendente />}>
        <Route path="/trocar-senha" element={<PaginaTrocarSenha />} />
      </Route>

      <Route element={<RotaProtegida />}>
        <Route
          element={
            <AjudaProvider>
              <LayoutAutenticado />
              <PainelAjuda />
            </AjudaProvider>
          }
        >
          <Route index element={<PaginaPainel />} />
          <Route path="/admin" element={<PaginaAdmin />} />
          <Route path="/alunos" element={<PaginaAlunos />} />
          <Route path="/calendario" element={<PaginaCalendario />} />
          <Route path="/chamada" element={<PaginaChamada />} />
          <Route path="/chamada/grade" element={<PaginaGradeMensal />} />
          <Route path="/conteudo" element={<PaginaConteudo />} />
          <Route path="/grade-horaria" element={<PaginaGradeHoraria />} />
          <Route path="/objetivos" element={<PaginaObjetivos />} />
          <Route path="/avaliacao" element={<PaginaAvaliacao />} />
          <Route path="/turmas/:turmaId/modalidade" element={<PaginaModalidade />} />
          <Route path="/instrumentos" element={<PaginaInstrumentos />} />
          <Route path="/notas" element={<PaginaNotas />} />
          <Route path="/turmas/:turmaId/anexos" element={<AnexosTurma />} />
          <Route path="/turmas/:turmaId/quadro" element={<QuadroMedias />} />
          <Route path="/turmas/:turmaId/alunos/:alunoId/boletim" element={<Boletim />} />
          <Route path="/contraturno/atividades" element={<PaginaAtividades />} />
          <Route path="/contraturno/atividades/:id/encontros" element={<PaginaPresencaEncontro />} />
          <Route path="/contraturno/matriculas" element={<PaginaMatriculas />} />
          <Route path="/aplicar" element={<PaginaAplicarConteudo />} />
          <Route path="/painel-performance" element={<PaginaPerformance />} />
          <Route path="/auditoria" element={<PaginaAuditoria />} />
          <Route path="/auditoria/:id" element={<PaginaDetalheAuditoria />} />
        </Route>
      </Route>

      <Route path="*" element={<PaginaNaoEncontrada />} />
    </Routes>
  );
}
