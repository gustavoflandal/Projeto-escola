package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// subpastas são as únicas pastas que a ferramenta cria e limpa dentro do diretório da
// linha de base.
var subpastas = []string{"medias", "alertas", "boletim", "painel-resumo"}

// gravarLinhaDeBase substitui o conteúdo das subpastas da ferramenta em dir.
func gravarLinhaDeBase(dir string, arquivos map[string][]byte) error {
	for _, s := range subpastas {
		if err := os.RemoveAll(filepath.Join(dir, s)); err != nil {
			return err
		}
	}
	nomes := make([]string, 0, len(arquivos))
	for n := range arquivos {
		nomes = append(nomes, n)
	}
	sort.Strings(nomes)
	for _, n := range nomes {
		destino := filepath.Join(dir, filepath.FromSlash(n))
		if err := os.MkdirAll(filepath.Dir(destino), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(destino, arquivos[n], 0o644); err != nil {
			return err
		}
	}
	return nil
}

// lerLinhaDeBase lê os arquivos das subpastas da ferramenta, por caminho relativo com "/".
func lerLinhaDeBase(dir string) (map[string][]byte, error) {
	arquivos := map[string][]byte{}
	for _, s := range subpastas {
		raiz := filepath.Join(dir, s)
		if _, err := os.Stat(raiz); os.IsNotExist(err) {
			continue
		}
		err := filepath.WalkDir(raiz, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			rel, err := filepath.Rel(dir, p)
			if err != nil {
				return err
			}
			dados, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			arquivos[filepath.ToSlash(rel)] = dados
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	if len(arquivos) == 0 {
		return nil, fmt.Errorf("%s não contém linha de base (esperava as pastas %s)", dir, strings.Join(subpastas, ", "))
	}
	return arquivos, nil
}
