package auditoria

import (
	"regexp"
	"strings"
)

var (
	reEdge    = regexp.MustCompile(`Edg(?:e|A|iOS)?/(\d+)`)
	reOpera   = regexp.MustCompile(`OPR/(\d+)`)
	reFirefox = regexp.MustCompile(`(?:Firefox|FxiOS)/(\d+)`)
	reChrome  = regexp.MustCompile(`(?:Chrome|CriOS)/(\d+)`)
	reSafari  = regexp.MustCompile(`Version/(\d+)[\d.]* .*Safari/`)
)

// ResumirNavegador devolve "família versão · sistema" (ex.: "Chrome 131 · Android") a partir do
// User-Agent. É regra de apresentação: o texto completo fica no detalhe (contrato 8.1).
func ResumirNavegador(ua string) string {
	if strings.TrimSpace(ua) == "" {
		return ""
	}
	familia := ""
	for _, c := range []struct {
		nome string
		re   *regexp.Regexp
	}{{"Edge", reEdge}, {"Opera", reOpera}, {"Firefox", reFirefox}, {"Chrome", reChrome}, {"Safari", reSafari}} {
		if m := c.re.FindStringSubmatch(ua); m != nil {
			familia = c.nome + " " + m[1]
			break
		}
	}
	sistema := ""
	switch {
	case strings.Contains(ua, "Android"):
		sistema = "Android"
	case strings.Contains(ua, "iPhone"), strings.Contains(ua, "iPad"), strings.Contains(ua, "iPod"):
		sistema = "iOS"
	case strings.Contains(ua, "Windows"):
		sistema = "Windows"
	case strings.Contains(ua, "Mac OS X"), strings.Contains(ua, "Macintosh"):
		sistema = "macOS"
	case strings.Contains(ua, "CrOS"):
		sistema = "ChromeOS"
	case strings.Contains(ua, "Linux"):
		sistema = "Linux"
	}
	switch {
	case familia != "" && sistema != "":
		return familia + " · " + sistema
	case familia != "":
		return familia
	case sistema != "":
		return sistema
	}
	return "Desconhecido"
}
