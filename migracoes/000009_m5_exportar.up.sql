-- M5: adiciona valor 'exportar' ao enum acao_auditoria para auditoria de download de boletim (regra inegociável 12).
ALTER TYPE acao_auditoria ADD VALUE IF NOT EXISTS 'exportar';
