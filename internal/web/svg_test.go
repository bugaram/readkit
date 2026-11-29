package web_test

import (
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"readkit/internal/core"
	"readkit/internal/web"
)

func TestHeroSVGShape(t *testing.T) {
	svg := web.HeroSVG(core.Demo())
	for _, want := range []string{
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 900 220"`,
		`width="100%"`,
		`<text x="51" y="103"`,
	} {
		if !strings.Contains(svg, want) {
			t.Errorf("hero SVG não contém %q", want)
		}
	}
}

func TestLanguagesSVGShape(t *testing.T) {
	svg := web.LanguagesSVG(core.Demo())
	if !strings.Contains(svg, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 760 `) {
		t.Fatalf("languages SVG com viewBox inesperado: %s", svg[:120])
	}
	if !strings.Contains(svg, ">LINGUAGENS</text>") {
		t.Error("languages SVG sem header")
	}
}

func TestStatsSVGShape(t *testing.T) {
	svg := web.StatsSVG(core.Demo())
	if !strings.Contains(svg, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 760 118"`) {
		t.Fatalf("stats SVG com viewBox inesperado: %s", svg[:120])
	}
	if !strings.Contains(svg, "STARS") {
		t.Error("stats SVG sem métrica")
	}
}

func TestFindingsSVGShape(t *testing.T) {
	svg := web.FindingsSVG(core.Demo())
	if !strings.Contains(svg, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 760 `) {
		t.Fatalf("findings SVG com viewBox inesperado: %s", svg[:120])
	}
	if !strings.Contains(svg, ">FINDINGS</text>") {
		t.Error("findings SVG sem header")
	}
}

func TestRuntimeSVGShape(t *testing.T) {
	svg := web.RuntimeSVG(core.Demo())
	if !strings.Contains(svg, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 760 `) {
		t.Fatalf("runtime SVG com viewBox inesperado: %s", svg[:120])
	}
	if !strings.Contains(svg, "listening on") {
		t.Error("runtime SVG sem footer de escuta")
	}
}

func TestProfileSVGShape(t *testing.T) {
	svg := web.ProfileSVG(core.Demo())
	if !strings.Contains(svg, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 760 `) {
		t.Fatalf("profile SVG com viewBox inesperado: %s", svg[:120])
	}
	if !strings.Contains(svg, `<rect x="0.5`) {
		t.Error("profile SVG sem card")
	}
}

func TestPulseSVGShape(t *testing.T) {
	svg := web.PulseSVG(core.Demo())
	if !strings.Contains(svg, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 920 200"`) {
		t.Fatalf("pulse SVG com viewBox inesperado: %s", svg[:120])
	}
	if !strings.Contains(svg, "PULSE") {
		t.Error("pulse SVG sem marcador")
	}
	if !strings.Contains(svg, "animate") {
		t.Error("pulse SVG sem animação")
	}
}

func TestStructureSVGRightAlignedPaths(t *testing.T) {
	svg := web.StructureSVG(core.Demo())
	if !strings.Contains(svg, `text-anchor="end"`) {
		t.Fatal("structure SVG sem rótulos de caminho alinhados à direita")
	}
	for _, line := range strings.Split(svg, "<text") {
		if !strings.Contains(line, `x="732.0"`) {
			continue
		}
		if !strings.Contains(line, `text-anchor="end"`) {
			t.Errorf("texto na borda direita sem âncora: %s", line[:120])
		}
	}
}

func TestBentoSVGTextDoesNotOverlap(t *testing.T) {
	svg := web.BentoSVG(core.Demo())
	re := regexp.MustCompile(`<text x="([^"]+)" y="([^"]+)"`)
	byX := map[string][]float64{}
	for _, m := range re.FindAllStringSubmatch(svg, -1) {
		y, err := strconv.ParseFloat(m[2], 64)
		if err != nil {
			t.Fatal(err)
		}
		byX[m[1]] = append(byX[m[1]], y)
	}
	if len(byX) < 3 {
		t.Fatalf("bento SVG com poucos blocos de texto: %d", len(byX))
	}
	for x, ys := range byX {
		sort.Float64s(ys)
		for i := 1; i < len(ys); i++ {
			if gap := ys[i] - ys[i-1]; gap < 12 {
				t.Errorf("texto sobreposto em x=%s: y=%.1f e y=%.1f (gap %.1f)", x, ys[i-1], ys[i], gap)
			}
		}
	}
}
