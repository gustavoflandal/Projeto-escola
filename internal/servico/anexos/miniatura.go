package anexos

import (
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
)

// maxLadoMiniatura é o lado maior máximo da miniatura em pixels.
const maxLadoMiniatura = 320

// GerarMiniatura lê uma imagem de src e escreve um PNG redimensionado em dst.
// O lado maior da imagem resultante é no máximo maxLadoMiniatura (320 px),
// mantendo a proporção. Devolve (largura, altura, erro).
// Para MIMEs sem suporte de decodificação na stdlib (webp, gif),
// devolve (0, 0, nil) — sem miniatura.
func GerarMiniatura(src io.Reader, mime string, dst io.Writer) (largura, altura int, err error) {
	var orig image.Image
	switch mime {
	case "image/jpeg":
		orig, err = jpeg.Decode(src)
	case "image/png":
		orig, err = png.Decode(src)
	default:
		// webp, gif: stdlib não suporta decodificação; sem miniatura.
		return 0, 0, nil
	}
	if err != nil {
		return 0, 0, fmt.Errorf("decodificar imagem para miniatura: %w", err)
	}

	bounds := orig.Bounds()
	w, h := bounds.Dx(), bounds.Dy()
	if w == 0 || h == 0 {
		return 0, 0, fmt.Errorf("imagem com dimensão zero")
	}

	// Calcular novas dimensões mantendo proporção.
	nw, nh := w, h
	if w > maxLadoMiniatura || h > maxLadoMiniatura {
		if w >= h {
			nw = maxLadoMiniatura
			nh = h * maxLadoMiniatura / w
			if nh == 0 {
				nh = 1
			}
		} else {
			nh = maxLadoMiniatura
			nw = w * maxLadoMiniatura / h
			if nw == 0 {
				nw = 1
			}
		}
	}

	// Redimensionar com interpolação bilinear simples (nearest-neighbor se o
	// fator for inteiro, bilinear caso contrário — implementado manualmente
	// para evitar dependência de golang.org/x/image).
	resized := escalarImagem(orig, nw, nh)

	if err := png.Encode(dst, resized); err != nil {
		return 0, 0, fmt.Errorf("codificar miniatura em PNG: %w", err)
	}
	return nw, nh, nil
}

// escalarImagem redimensiona img para (nw, nh) usando interpolação bilinear.
func escalarImagem(img image.Image, nw, nh int) image.Image {
	src := img.Bounds()
	sw, sh := src.Dx(), src.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))

	for y := 0; y < nh; y++ {
		// Coordenada no espaço da imagem original (ponto flutuante).
		srcY := (float64(y)+0.5)*float64(sh)/float64(nh) - 0.5
		y0 := int(srcY)
		y1 := y0 + 1
		fy := srcY - float64(y0)
		if y0 < 0 {
			y0 = 0
		}
		if y1 >= sh {
			y1 = sh - 1
		}

		for x := 0; x < nw; x++ {
			srcX := (float64(x)+0.5)*float64(sw)/float64(nw) - 0.5
			x0 := int(srcX)
			x1 := x0 + 1
			fx := srcX - float64(x0)
			if x0 < 0 {
				x0 = 0
			}
			if x1 >= sw {
				x1 = sw - 1
			}

			// Bilinear: media ponderada dos 4 vizinhos.
			c00 := rgbaF(img.At(src.Min.X+x0, src.Min.Y+y0))
			c10 := rgbaF(img.At(src.Min.X+x1, src.Min.Y+y0))
			c01 := rgbaF(img.At(src.Min.X+x0, src.Min.Y+y1))
			c11 := rgbaF(img.At(src.Min.X+x1, src.Min.Y+y1))

			r := lerp2(c00[0], c10[0], c01[0], c11[0], fx, fy)
			g := lerp2(c00[1], c10[1], c01[1], c11[1], fx, fy)
			b := lerp2(c00[2], c10[2], c01[2], c11[2], fx, fy)
			a := lerp2(c00[3], c10[3], c01[3], c11[3], fx, fy)

			dst.SetRGBA(x, y, color.RGBA{
				R: clamp(r),
				G: clamp(g),
				B: clamp(b),
				A: clamp(a),
			})
		}
	}
	return dst
}

func rgbaF(c color.Color) [4]float64 {
	r, g, b, a := c.RGBA()
	// RGBA devolve valores pre-multiplicados em [0, 65535].
	if a == 0 {
		return [4]float64{}
	}
	fa := float64(a) / 65535.0
	return [4]float64{
		float64(r) / 65535.0 / fa * 255.0,
		float64(g) / 65535.0 / fa * 255.0,
		float64(b) / 65535.0 / fa * 255.0,
		fa * 255.0,
	}
}

func lerp(a, b, t float64) float64 { return a*(1-t) + b*t }

func lerp2(c00, c10, c01, c11, fx, fy float64) float64 {
	return lerp(lerp(c00, c10, fx), lerp(c01, c11, fx), fy)
}

func clamp(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v + 0.5)
}
