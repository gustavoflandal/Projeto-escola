package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"
)

// cliente fala apenas com a API HTTP do Alcance, como o frontend: entra com e-mail e
// senha e mantém o cookie de sessão. Só faz leituras (GET) depois do login; por isso
// não precisa do token CSRF, que o servidor exige apenas em escrita.
type cliente struct {
	base string
	http *http.Client
}

func novoCliente(base string) (*cliente, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}
	return &cliente{
		base: strings.TrimRight(base, "/"),
		http: &http.Client{Jar: jar, Timeout: 60 * time.Second},
	}, nil
}

func (c *cliente) entrar(ctx context.Context, email, senha string) error {
	corpo, _ := json.Marshal(map[string]string{"email": email, "senha": senha})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+"/api/v1/sessao", bytes.NewReader(corpo))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("login: %w", err)
	}
	defer resp.Body.Close()
	dados, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("login recusado (HTTP %d): %s", resp.StatusCode, dados)
	}
	return nil
}

// obter faz um GET e devolve status e corpo.
func (c *cliente) obter(ctx context.Context, caminho string, query url.Values) (int, []byte, error) {
	alvo := c.base + "/api/v1" + caminho
	if len(query) > 0 {
		alvo += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, alvo, nil)
	if err != nil {
		return 0, nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("GET %s: %w", caminho, err)
	}
	defer resp.Body.Close()
	dados, err := io.ReadAll(resp.Body)
	return resp.StatusCode, dados, err
}

// Respostas mínimas usadas só para navegar (ids); o conteúdo gravado é o corpo bruto.
type (
	paginaTurmas struct {
		Itens []struct {
			ID   string `json:"id"`
			Nome string `json:"nome"`
		} `json:"itens"`
		Total int `json:"total"`
	}
	alunoRef struct {
		ID string `json:"id"`
	}
	periodosResp struct {
		Periodos []struct {
			ID     string `json:"id"`
			Numero int    `json:"numero"`
		} `json:"periodos"`
	}
)

type turmaRef struct{ ID, Nome string }

// capturar percorre todas as turmas e devolve os arquivos da linha de base, por caminho
// relativo (com "/"). O JSON sai canônico; o boletim.html sai normalizado.
//
// Layout:
//
//	medias/<turma>.json                      GET /turmas/{id}/medias
//	alertas/<turma>.json                     GET /turmas/{id}/alertas
//	boletim/<turma>/<aluno>.json             GET /turmas/{id}/alunos/{aluno}/boletim
//	boletim/<turma>/<aluno>.html             GET /turmas/{id}/alunos/{aluno}/boletim.html
//	painel-resumo/<turma>/periodo-<n>.json   GET /painel/resumo?turmaId=&periodoId=
//
// Resposta diferente de 200 não aborta: vira o conteúdo do arquivo (status e corpo),
// para que a mudança de status também apareça como diferença.
func (c *cliente) capturar(ctx context.Context, log func(string, ...any)) (map[string][]byte, error) {
	arquivos := map[string][]byte{}

	guardarJSON := func(nome string, status int, corpo []byte) error {
		if status != http.StatusOK {
			corpo, _ = json.Marshal(map[string]any{"_status": status, "_corpo": string(corpo)})
		}
		can, err := canonicalizar(corpo)
		if err != nil {
			return fmt.Errorf("%s: %w", nome, err)
		}
		arquivos[nome] = can
		return nil
	}

	var turmas []turmaRef
	for pagina := 1; ; pagina++ {
		status, corpo, err := c.obter(ctx, "/turmas", url.Values{"pagina": {fmt.Sprint(pagina)}, "tamanhoPagina": {"100"}})
		if err != nil {
			return nil, err
		}
		if status != http.StatusOK {
			return nil, fmt.Errorf("GET /turmas: HTTP %d: %s", status, corpo)
		}
		var p paginaTurmas
		if err := json.Unmarshal(corpo, &p); err != nil {
			return nil, fmt.Errorf("GET /turmas: %w", err)
		}
		for _, t := range p.Itens {
			turmas = append(turmas, turmaRef{t.ID, t.Nome})
		}
		if len(turmas) >= p.Total || len(p.Itens) == 0 {
			break
		}
	}
	if len(turmas) == 0 {
		return nil, fmt.Errorf("nenhuma turma encontrada: o banco está vazio?")
	}

	for _, t := range turmas {
		log("turma %s (%s)", t.Nome, t.ID)

		for _, r := range []struct{ dir, rota string }{
			{"medias", "/turmas/" + t.ID + "/medias"},
			{"alertas", "/turmas/" + t.ID + "/alertas"},
		} {
			status, corpo, err := c.obter(ctx, r.rota, nil)
			if err != nil {
				return nil, err
			}
			if err := guardarJSON(r.dir+"/"+t.ID+".json", status, corpo); err != nil {
				return nil, err
			}
		}

		// Alunos inativos (transferidos) também têm boletim: entram na captura.
		status, corpo, err := c.obter(ctx, "/turmas/"+t.ID+"/alunos", url.Values{"incluirInativos": {"true"}})
		if err != nil {
			return nil, err
		}
		if status != http.StatusOK {
			return nil, fmt.Errorf("GET alunos da turma %s: HTTP %d: %s", t.ID, status, corpo)
		}
		var alunos []alunoRef
		if err := json.Unmarshal(corpo, &alunos); err != nil {
			return nil, fmt.Errorf("alunos da turma %s: %w", t.ID, err)
		}
		for _, a := range alunos {
			base := "/turmas/" + t.ID + "/alunos/" + a.ID + "/boletim"
			status, corpo, err := c.obter(ctx, base, nil)
			if err != nil {
				return nil, err
			}
			if err := guardarJSON("boletim/"+t.ID+"/"+a.ID+".json", status, corpo); err != nil {
				return nil, err
			}
			status, corpo, err = c.obter(ctx, base+".html", nil)
			if err != nil {
				return nil, err
			}
			html := normalizarHTML(string(corpo))
			if status != http.StatusOK {
				html = fmt.Sprintf("HTTP %d\n%s", status, html)
			}
			arquivos["boletim/"+t.ID+"/"+a.ID+".html"] = []byte(html)
		}

		status, corpo, err = c.obter(ctx, "/painel/periodos", url.Values{"turmaId": {t.ID}})
		if err != nil {
			return nil, err
		}
		if status != http.StatusOK {
			return nil, fmt.Errorf("GET períodos da turma %s: HTTP %d: %s", t.ID, status, corpo)
		}
		var ps periodosResp
		if err := json.Unmarshal(corpo, &ps); err != nil {
			return nil, fmt.Errorf("períodos da turma %s: %w", t.ID, err)
		}
		for _, p := range ps.Periodos {
			status, corpo, err := c.obter(ctx, "/painel/resumo", url.Values{"turmaId": {t.ID}, "periodoId": {p.ID}})
			if err != nil {
				return nil, err
			}
			if err := guardarJSON(fmt.Sprintf("painel-resumo/%s/periodo-%d.json", t.ID, p.Numero), status, corpo); err != nil {
				return nil, err
			}
		}
	}
	return arquivos, nil
}
