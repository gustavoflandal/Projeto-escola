// Aplica o tema salvo antes da pintura, para evitar piscar.
// Arquivo externo (e não <script> inline) por causa da CSP script-src 'self' do servidor.
try {
  var t = localStorage.getItem('alcance.tema');
  if (t === 'claro' || t === 'escuro') document.documentElement.setAttribute('data-tema', t);
} catch (e) {
  /* armazenamento indisponível: segue o tema do sistema */
}
