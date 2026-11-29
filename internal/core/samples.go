package core

func Samples() map[string]Project {
	return map[string]Project{
		"readkit":   Readkit(),
		"resong":    sampleResong(),
		"loopgamer": sampleLoopgamer(),
	}
}

func Demo() Project {
	p := sampleResong()
	p.ID = "readkit"
	p.Homepage = "https://readkit.project/v1"
	p.Listen.Host = "0.0.0.0"
	p.Stars = 128
	p.Metrics = append([]Metric{{Label: "Stars", Value: "128", Hint: "no GitHub"}}, p.Metrics...)
	p.TerminalLines = []TerminalLine{
		{Text: p.Title() + " " + p.Version, Type: "title"},
		{Text: "git clone https://github.com/fraudar/resong", Type: "cmd"},
		{Text: "flutter pub get", Type: "cmd"},
		{Text: "resolving deps", Type: "info"},
		{Text: "flutter build windows --release", Type: "cmd"},
	}
	return p
}

func sampleResong() Project {
	return Project{
		ID: "resong", Name: "resong", Owner: "fraudar",
		RepoURL:         "https://github.com/fraudar/resong",
		Tagline:         "Player de música multiplataforma, leve e standalone",
		Description:     "Um único app Flutter com motor local embutido em Dart para Windows, Linux, Android e iOS. Sem servidor externo, sem banco remoto e sem configuração complicada.",
		Language:        "pt",
		PrimaryLanguage: "Dart", Version: "v0.2.1", License: "MIT", Status: StatusStable,
		AccentPreset: "sand", Topics: []string{"flutter", "dart", "music", "desktop", "mobile"},
		Stack:  []string{"dart", "flutter", "cpp", "cmake"},
		Layout: Layout{Sections: append([]string(nil), AllSections...)},
		Features: []string{
			"Motor local standalone sem banco remoto",
			"Busca de faixas e letras sincronizadas",
			"Builds nativos para Windows, Linux, Android e iOS",
		},
		SecondaryLanguages: []Language{
			{Name: "Dart", Percent: 93.5, Color: "00B4AB"},
			{Name: "C++", Percent: 2.5, Color: "F34B7D"},
			{Name: "CMake", Percent: 1.9, Color: "DA3434"},
			{Name: "JavaScript", Percent: 1.1, Color: "F1E05A"},
			{Name: "Kotlin", Percent: 0.5, Color: "A97BFF"},
		},
		Commands: []Command{
			{Label: "Windows", Command: "releases/resong-windows-x64.exe"},
			{Label: "Build", Command: "flutter build windows --release"},
			{Label: "Android", Command: "flutter build apk --release"},
		},
		APIRoutes: []APIRoute{
			{Method: "GET", Path: "/api/songs/search", Summary: "Busca faixas nos provedores", Group: "songs"},
			{Method: "GET", Path: "/api/lyrics", Summary: "Busca letras sincronizadas", Group: "lyrics"},
			{Method: "POST", Path: "/api/download", Summary: "Salva faixa com metadados", Group: "download"},
			{Method: "GET", Path: "/api/health", Summary: "Healthcheck do motor local", Group: "health"},
		},
		Traffic: []TrafficEdge{
			{From: "flutter", To: "/api/songs/search", Label: "GET"},
			{From: "flutter", To: "/api/lyrics", Label: "GET"},
			{From: "flutter", To: "/api/download", Label: "POST"},
		},
		Listen: ListenInfo{Host: "127.0.0.1", Port: "8080", Protocol: "http"},
		Metrics: []Metric{
			{Label: "Stars", Value: "0", Hint: "no GitHub"},
			{Label: "Linguagens", Value: "11", Hint: "no repositório"},
			{Label: "Plataformas", Value: "4", Hint: "Windows, Linux, Android, iOS"},
		},
		Findings: []Finding{
			{Severity: SeverityLow, Title: "Application ID", Detail: "Definir ID único Android antes de publicar", Confidence: "high"},
			{Severity: SeverityLow, Title: "Signing config", Detail: "Configurar assinatura da release Android", Confidence: "high"},
		},
		SourceContext: SourceContext{
			Files: []string{"README.md", "pubspec.yaml", "app/lib/main.dart", "app/android/app/build.gradle.kts"},
			Notes: []string{"Amostra local de github.com/fraudar/resong"},
		},
	}
}

func sampleLoopgamer() Project {
	return Project{
		ID: "loopgamer", Name: "loopgamer", Owner: "fraudar",
		RepoURL:         "https://github.com/fraudar/loopgamer",
		Tagline:         "Emulador de consoles retro para Android com cores libretro",
		Description:     "Frontend Flutter e backend nativo Kotlin/C++/JNI rodando núcleos libretro como PPSSPP, PCSX-ReARMed, mGBA, Snes9x e Dolphin.",
		Language:        "pt",
		PrimaryLanguage: "Dart", Version: "v1.0.0", License: "MIT", Status: StatusStable,
		AccentPreset: "ember", Topics: []string{"flutter", "android", "emulator", "libretro", "vulkan"},
		Stack:  []string{"dart", "flutter", "kotlin", "cpp"},
		Layout: Layout{Sections: append([]string(nil), AllSections...)},
		Features: []string{
			"7+ núcleos libretro com aceleração Vulkan",
			"Integração com catálogo remoto RomM",
			"Save states atômicos via backend JNI nativo",
		},
		SecondaryLanguages: []Language{
			{Name: "Dart", Percent: 71.2, Color: "00B4AB"},
			{Name: "Kotlin", Percent: 13.4, Color: "A97BFF"},
			{Name: "C++", Percent: 9.8, Color: "F34B7D"},
			{Name: "C", Percent: 3.1, Color: "555555"},
		},
		Commands: []Command{
			{Label: "Build", Command: "./build-apk.sh"},
			{Label: "Lint", Command: "flutter analyze"},
			{Label: "Testes", Command: "flutter test"},
		},
		APIRoutes: []APIRoute{
			{Method: "GET", Path: "/api/games", Summary: "Lista jogos da biblioteca", Group: "games"},
			{Method: "GET", Path: "/api/romm/catalog", Summary: "Catálogo remoto RomM", Group: "romm"},
			{Method: "POST", Path: "/api/saves", Summary: "Salva estado atomicamente", Group: "saves"},
		},
		Traffic: []TrafficEdge{
			{From: "flutter", To: "/api/games", Label: "GET"},
			{From: "flutter", To: "/api/romm/catalog", Label: "GET"},
			{From: "flutter", To: "/api/saves", Label: "POST"},
		},
		Listen: ListenInfo{Host: "127.0.0.1", Port: "8081", Protocol: "http"},
		Metrics: []Metric{
			{Label: "Stars", Value: "0", Hint: "no GitHub"},
			{Label: "Testes", Value: "32", Hint: "unitários e de widgets"},
			{Label: "Cores", Value: "7+", Hint: "núcleos libretro"},
		},
		SourceContext: SourceContext{
			Files: []string{"README.md", "pubspec.yaml", "build-apk.sh", "docs/BACKEND.md", "docs/FRONTEND.md"},
			Notes: []string{"Amostra local de github.com/fraudar/loopgamer"},
		},
	}
}
