package api

import (
	"sync"
	"time"
)

// limitador é um balde de fichas por chave (IP), em memória. Protege as rotas
// sem sessão contra abuso; o bloqueio por conta (RF-AUT-01) fica no serviço.
type limitador struct {
	mu         sync.Mutex
	capacidade float64
	recarga    float64 // fichas por segundo
	baldes     map[string]*balde
	relogio    func() time.Time

	ultimaLimpeza time.Time
}

// maxChaves limita a memória do limitador; a limpeza roda no máximo uma vez por minuto.
const maxChaves = 10000

type balde struct {
	fichas float64
	visto  time.Time
}

func novoLimitador(porMinuto int, relogio func() time.Time) *limitador {
	return &limitador{
		capacidade: float64(porMinuto),
		recarga:    float64(porMinuto) / 60,
		baldes:     map[string]*balde{},
		relogio:    relogio,
	}
}

// permitir consome uma ficha da chave; devolve falso se não houver.
func (l *limitador) permitir(chave string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	agora := l.relogio()
	b, ok := l.baldes[chave]
	if !ok {
		if len(l.baldes) >= maxChaves {
			if agora.Sub(l.ultimaLimpeza) > time.Minute {
				l.limpar(agora)
				l.ultimaLimpeza = agora
			}
			if len(l.baldes) >= maxChaves {
				return false // teto rígido: sob inundação, chaves novas são recusadas
			}
		}
		b = &balde{fichas: l.capacidade, visto: agora}
		l.baldes[chave] = b
	}
	b.fichas = min(l.capacidade, b.fichas+agora.Sub(b.visto).Seconds()*l.recarga)
	b.visto = agora
	if b.fichas < 1 {
		return false
	}
	b.fichas--
	return true
}

func (l *limitador) limpar(agora time.Time) {
	for k, b := range l.baldes {
		if agora.Sub(b.visto) > 2*time.Minute { // balde cheio de novo: pode ser descartado
			delete(l.baldes, k)
		}
	}
}
