# gopeekgo — instrukcje dla Claude Code

Projekt: podgląd Quick Look plików Markdown na macOS, renderowany bibliotekami rodziny: `gomdgo`
(Markdown → HTML), `gomermaidgo` (bloki `mermaid` → SVG), `gohighlightgo` (kolorowanie bloków kodu) i `gomathgo`
(wzory LaTeX → MathML). Kod Go jest łączony z rozszerzeniem jako archiwum C,
więc podgląd powstaje w procesie rozszerzenia: bez JavaScriptu, bez uruchamiania programów, bez sieci.
Cel właściciela: testować nasze biblioteki na każdym pliku, jaki ma pod ręką, i mieć jednego z pierwszych
prawdziwych konsumentów wydanych wersji.

Stan (2026-11-26): **wydana wersja 0.1.0, repozytorium publiczne** (ADR 0004; ADR 0003, uzupełnienie: przed
24 h fuzzingu `gohighlightgo`, wynik w `docs/testing.md`). Wersja 0.2.0 (ADR 0006, 0007): podgląd plików Mermaid i kodu,
`gomermaidgo` v0.2.0, Go 1.26. Wersja 0.2.1 (2026-12-14): `gomermaidgo` v0.3.0, `gohighlightgo` v0.2.0. Wersja 0.2.2 (2026-12-31;
ADR 0008): wzory przez `gomathgo` v0.1.0 jako MathML, `gomdgo` v0.2.2, `gomermaidgo` v0.3.1. Wersja 0.3.0 (2027-01-01; ADR 0009): front matter, skróty emoji (gemoji), obrazki lokalne osadzane jako `data:`, `gomdgo` v0.3.0. Kolorowanie włączone; polecenie `cmd/gopeekgo-render` daje tę samą stronę
co rozszerzenie. Zainstalowany lokalnie w `~/Applications/GoPeekGo.app`.
Zacznij od `README.md`, potem `docs/adr/0001-scope-and-build.md`, `docs/roadmap.md`, `docs/testing.md`.
Układ repozytorium i README trzymają schemat publicznych bibliotek rodziny (ADR 0002): w korzeniu tylko
`LICENSE`, `NOTICE`, `README.md`, `go.mod`, `go.sum`, `.gitignore`; nowe pliki idą do katalogów.

## Układ

- `preview/`: `preview.Page(src, title)` buduje kompletną stronę HTML (czyste Go, testy bez macOS);
  `style.css` jest wbudowany przez `embed`. `Page` nie zwraca błędu: błąd diagramu trafia na stronę w miejscu
  diagramu, panika biblioteki zamienia się w stronę ze śladem stosu (to sygnał błędu do zgłoszenia w bibliotece).
- `preview/formats.go`: `preview.File(src, name)` wybiera stronę po rozszerzeniu (Markdown, Mermaid, kod źródłowy;
  ADR 0006). Lista rozszerzeń musi się zgadzać z `macos/App-Info.plist` (test).
- `bridge/`: `GopeekgoPreview` i `GopeekgoFree` eksportowane do C; deklaracje dla Swifta są w `macos/bridge.h`
  i muszą się zgadzać z `bridge/main.go`.
- `macos/`: `PreviewProvider.swift` (rozszerzenie, podgląd oparty na danych: oddaje systemowi gotowy HTML),
  `App.swift` (aplikacja-nośnik), pliki `Info.plist` i uprawnienia (rozszerzenie działa w piaskownicy).
- `macos/build.sh`: `go build -buildmode=c-archive`, `swiftc`, podpis ad hoc, instalacja i rejestracja
  (`lsregister`, `pluginkit`). Bez projektu Xcode. Rejestracja bywa spóźniona, dlatego skrypt ją ponawia.
  `TAGS=nohighlight` buduje bez kolorowania; `LICENSE`, `NOTICE` i teksty OFL czcionek trafiają do `Resources`.
- `cmd/gopeekgo-render`: ta sama strona co rozszerzenie, z wiersza poleceń (pomiary, oglądanie w przeglądarce).
- `tools/bench`, `tools/features`: powtarzalne porównanie z QLMarkdown (`docs/benchmark.md`). QLMarkdown dostaje
  ustalone flagi z `tools/internal/rival` (nie zależy od ustawień w jego aplikacji); `tools/bench` sam buduje
  aplikację do wierszy rozmiaru; wsad pilnuje `testdata/SHA256SUMS` i test w `tools/bench`. Zmiana wsadu =
  nowe sumy i nowa sekcja w `docs/testing.md`.
- Wersja: `preview.Version`; `CFBundleShortVersionString` w `macos/*-Info.plist` musi być taki sam (test).
- **Wszystkie komentarze i dokumenty po angielsku** (ADR 0005): Go (także testy i kod nieeksportowany), Swift,
  `bridge.h`, `build.sh`, `docs/` z ADR. Wyjątki: zamrożony wsad `testdata/bench/` i ten plik.

Aplikacja przedstawia się jako **GoPeekGo** (nazwa wyświetlana w Ustawieniach, okno, stopka; ADR 0005); wszystko
inne zostaje małymi literami. Identyfikatory paczek: `com.polestorm.gopeekgo` i `com.polestorm.gopeekgo.extension`. Obsługiwany typ pliku:
`net.daringfireball.markdown`.

## Zależności

- `go.mod` wskazuje wydane wersje: `gomdgo` v0.3.0, `gomermaidgo` v0.3.1, `gohighlightgo` v0.2.0 i `gomathgo` v0.1.0, bez `replace`. To celowe: projekt
  sprawdza publiczne API tak, jak widzi je odbiorca. Wersji `gomdgo` v0.1.0 nie używamy: jej znacznik został
  przesunięty po wydaniu i ma dwie różne treści (`../gomdgo/docs/adr/0017-version-0.1.1-and-immutable-tags.md`).
- Żeby obejrzeć niewydaną zmianę biblioteki, użyj lokalnie `go.work` (`go work init . ../gomdgo`) i nie
  commituj go; do zrobienia: przełącznik w `macos/build.sh` (`docs/roadmap.md`).
- Kolorowanie składni z `../gohighlightgo` jest **domyślnie włączone** (opt-out, ADR 0003): `preview/highlight.go`
  z `//go:build !nohighlight`, `preview/nohighlight.go` z `//go:build nohighlight`. Testy uruchamiaj w obu
  wariantach (`go test ./...` i `go test -tags nohighlight ./...`). H5 zmierzone 2026-11-26 (`docs/testing.md`);
  po każdym nowym wydaniu `gohighlightgo` (np. kolejne języki): `go get …@vX`, testy, `tools/bench` w obu wariantach.
- Wzory z `../gomathgo` też są **domyślnie włączone** (ADR 0008; gomdgo ADR 0019 pkt 7): `preview/math.go`
  z `//go:build !nomath`, `preview/nomath.go` z `//go:build nomath`; wyjście MathML (rysuje je WebKit), bez SVG
  i bez czcionki. Testy we wszystkich czterech kombinacjach znaczników `nohighlight` i `nomath`.
- **Kolejne znaczniki wersji tylko na decyzję właściciela**; znaczników nie przesuwamy (jak ADR 0017 w `gomdgo`).

## Jak pracujemy

- **reguły wspólne rodziny go*go** są w globalnym `~/.claude/CLAUDE.md` (sekcja „Układ repozytoriów go*go”
  oraz sekcje o atrybucji commitów, tagach, języku kodu, porównaniach i fuzzingu) i nie są tu powtarzane; ten
  plik podaje tylko to, co własne dla projektu, oraz odstępstwa, które mają pierwszeństwo;
- brak funkcji albo błąd renderowania naprawiamy w bibliotece (`../gomdgo`, `../gomermaidgo`), nie obchodzimy
  tutaj; tu jest tylko strona podglądu, arkusz stylów i część macOS. Uwaga: w `gomdgo` każda zmiana plików `*.go`
  pakietu `markdown/` zeruje licznik fuzzingu, więc znaleziska zbieraj w paczki i zapisuj jako uwagi;
- kodu innych podglądów i parserów Markdown nie czytamy (zasada rodowodu rodziny, `../gomdgo/docs/provenance.md`);
  konkurencję uruchamiamy jako czarną skrzynkę i mierzymy;
- **porównania muszą być powtarzalne** (reguła właściciela z 2026-11-26): każda liczba i każdy wiersz porównania
  z konkurencją w `README.md` ma wskazany wsad i metodę, a pomiar da się powtórzyć jednym poleceniem na plikach
  z repozytorium. Czas, pamięć i rozmiar: `go run ./tools/bench` na `testdata/bench/`, opis w `docs/benchmark.md`,
  wyniki w `docs/testing.md`. Pomiarów doraźnych nie publikujemy. Wiersze o funkcjach: `go run ./tools/features` na `testdata/features/` (jeden plik na funkcję);
- liczby są datowane i podpisane sposobem pomiaru; w `docs/testing.md` i w sekcji „Why” README porównania podajemy jako przewagę w procentach (tabela
  porównania w README nie ma kolumny procentów, decyzja właściciela z 2026-11-26),
  `(konkurent − gopeekgo) / konkurent × 100%`; wartość ujemną też zapisujemy; `README.md` uaktualniamy razem
  z `docs/testing.md`;
- po każdej zmianie części macOS: `macos/build.sh install` i obejrzenie podglądu (`qlmanage -p plik.md`); w liście
  `pluginkit -m -A -p com.apple.quicklook.preview` znak `+` oznacza rozszerzenie włączone, `-` wyłączone;
- nazwy plików, pakietów i identyfikatorów po angielsku (także w Swifcie); komentarze i dokumentacja też po
  angielsku (ADR 0005, odstępstwo od reguły rodziny); teksty widoczne dla użytkownika aplikacji też po angielsku (decyzja właściciela z 2026-11-26);
- repozytorium `github.com/polestorm/gopeekgo` (publiczne od 2026-11-26); `gomdgo`, `gomermaidgo`
  i `gohighlightgo` są publiczne;
  commit i push tylko na prośbę właściciela.
