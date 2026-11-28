package tmpl

// Typography rule for this file: no one-letter word (a, i, o, u, w, z and
// their capitals) and no em dash may end a line. Every such word is followed
// by a non-breaking space (\u00a0). TestPolishNoOrphans enforces it.
//
// "[UZUPEŁNIJ" marks content that still needs real data. TestNoPlaceholders
// fails while any marker is present, so a placeholder cannot reach production.

var sitePL = finalize(SiteData{
	NavItems: []NavItem{
		{Label: "Hangar", Href: "/pl/hangar", Key: "hangar"},
		{Label: "Scenariusze", Href: "/pl/scenarios", Key: "scenarios"},
		{Label: "Realizacje", Href: "/pl/projects", Key: "projects"},
		{Label: "Programy", Href: "/pl/programs", Key: "programs"},
		{Label: "Aktualności", Href: "/pl/news", Key: "news"},
		{Label: "Za sterami", Href: "/pl/crew", Key: "crew"},
		{Label: "Nawiąż łączność", Href: "/pl/contact", Key: "contact"},
	},

	Strings: map[string]string{
		"nav.toggle_open":         "Otwórz menu",
		"nav.toggle_close":        "Zamknij menu",
		"nav.lang_label":          "Wybierz język",
		"footer.about":            "Polskie systemy bezzałogowe projektowane i\u00a0produkowane lokalnie, w\u00a0Rzeszowie.",
		"footer.nav_title":        "Nawigacja",
		"footer.contact_title":    "Kontakt",
		"footer.copyright":        "© Eagle Aerospace · Wszelkie prawa zastrzeżone",
		"flash.contact_success":   "Dziękujemy. Wiadomość trafiła do naszego zespołu —\u00a0odezwiemy się tak szybko, jak to możliwe.",
		"flash.contact_error":     "Sprawdź podświetlone pola i\u00a0spróbuj ponownie.",
		"err.contact.name":        "Podaj imię i\u00a0nazwisko.",
		"err.contact.email_req":   "Podaj adres e-mail.",
		"err.contact.email_inv":   "Podaj poprawny adres e-mail.",
		"err.contact.topic":       "Wybierz temat zgłoszenia.",
		"err.contact.message_req": "Napisz krótką wiadomość.",
		"err.contact.message_min": "Wiadomość jest zbyt krótka —\u00a0opisz pokrótce, czego dotyczy.",
		"badge.new":               "Nowe",
		"news.kind.module":        "Nowy moduł",
		"news.kind.project":       "Nowy projekt",
		"news.kind.completed":     "Ukończenie projektu",
		"scenario.platforms":      "Platformy",
		"program.partner":         "Partner",
	},

	Meta: map[string]PageMeta{
		"home": {
			Title:    "Eagle Aerospace - Systemy Bezzałogowe",
			MetaDesc: "Polska firma projektująca bezzałogowe statki powietrzne dla sektora publicznego, służb mundurowych i\u00a0instytucji badawczych.",
		},
		"hangar": {
			Title:    "Hangar - Eagle Aerospace",
			MetaDesc: "Katalog platform bezzałogowych Eagle Aerospace —\u00a0płatowce, VTOL i\u00a0wielowirnikowce do pracy w\u00a0trudnym terenie oraz przenoszenia ładunku.",
		},
		"scenarios": {
			Title:    "Scenariusze - Eagle Aerospace",
			MetaDesc: "Wykrywanie pożarów lasów, rozpoznanie wnętrz budynków, poszukiwania w\u00a0górach, powodzie i\u00a0transport pilnych ładunków —\u00a0zastosowania platform Eagle Aerospace dla służb i\u00a0sektora publicznego.",
		},
		"news": {
			Title:    "Aktualności - Eagle Aerospace",
			MetaDesc: "Nowe moduły, nowe projekty i\u00a0ukończone prace zespołu Eagle Aerospace.",
		},
		"programs": {
			Title:    "Programy - Eagle Aerospace",
			MetaDesc: "Programy badawcze Eagle Aerospace realizowane z\u00a0uczelniami technicznymi: EagleEDU i\u00a0EagleAI.",
		},
		"projects": {
			Title:    "Realizacje - Eagle Aerospace",
			MetaDesc: "Wdrożenia, testy w\u00a0terenie i\u00a0projekty na zamówienie platform Eagle Aerospace.",
		},
		"crew": {
			Title:    "Za sterami - Eagle Aerospace",
			MetaDesc: "Zespół inżynierów i\u00a0konstruktorów Eagle Aerospace.",
		},
		"contact": {
			Title:    "Nawiąż łączność - Eagle Aerospace",
			MetaDesc: "Skontaktuj się z\u00a0zespołem inżynierskim Eagle Aerospace.",
		},
	},

	Home: HomePageData{
		Tagline: "Eagle Aerospace · Rzeszów",
		Heading: "Bezzałogowe systemy lotnicze dla wymagających środowisk.",
		Lead: "Eagle Aerospace projektuje i\u00a0produkuje bezzałogowe statki powietrzne dla " +
			"sektora publicznego, służb mundurowych oraz instytucji badawczych. Konstruujemy " +
			"je od podstaw, z\u00a0myślą o\u00a0zadaniach w\u00a0trudnym terenie i\u00a0w\u00a0wymagających warunkach.",
		CTACatalog: "Zobacz katalog platform",
		CTAContact: "Nawiąż łączność",
		Stats: []HomeStat{
			{Key: "Klasy platform", Value: "Płatowce · VTOL · Wielowirnikowce"},
			{Key: "Projektowanie", Value: "Lokalne, od podstaw"},
			{Key: "Lokalizacja", Value: "Rzeszów · Dolina Lotnicza"},
		},
		Statement:    "Standardowe drony zatrzymują się tam, gdzie zaczyna się prawdziwe zadanie.",
		AreasEyebrow: "Obszary zastosowań",
		AreasHeading: "Co projektujemy i\u00a0dla kogo",
		AreasLead:    "Trzy główne kierunki, dla których projektujemy nasze platformy.",
		Highlights: []MediaCard{
			{
				Title:   "Inspekcje techniczne",
				Text:    "Przegląd infrastruktury liniowej, mostów, elektrowni i\u00a0instalacji przemysłowych —\u00a0bez angażowania ekip wspinaczkowych i\u00a0bez przerywania pracy obiektu.",
				ImgPath: "/content/img/drone_scan.png",
				Alt:     "Dron inspekcjonujący instalację przemysłową",
			},
			{
				Title:   "Rozszerzone operacje",
				Text:    "Współpraca wielu platform w\u00a0jednej misji: stacja naziemna, łącze danych, koordynacja i\u00a0wymiana telemetrii w\u00a0czasie rzeczywistym.",
				ImgPath: "/content/img/map_network.png",
				Alt:     "Sieć współpracujących platform nad obszarem operacji",
			},
			{
				Title:   "Mapowanie i\u00a0rozpoznanie",
				Text:    "Wysokiej rozdzielczości skanowanie terenu, fotogrametria i\u00a0ortofotomapy. Dane gotowe do dalszej analizy w\u00a0GIS i\u00a0systemach decyzyjnych.",
				ImgPath: "/content/img/scan_terrain.png",
				Alt:     "Mapowanie terenu i\u00a0sieć transmisji danych",
			},
		},
		LatestEyebrow: "Aktualności",
		LatestHeading: "Najnowsze",
		LatestCTA:     "Wszystkie aktualności",
		CTABandText:   "Działamy, gdy inni muszą pozostać na ziemi.",
		CTABandLead:   "Opisz nam zadanie —\u00a0porozmawiasz bezpośrednio z\u00a0inżynierami, którzy projektują nasze platformy.",
		CTABandButton: "Nawiąż łączność",
	},

	Hangar: HangarPageData{
		Heading: "Hangar",
		Tagline: "Budujemy maszyny, które mają zadanie do wykonania",
		Lead: "Oferujemy szerokie spektrum platform bezzałogowych dostosowanych do różnych klas " +
			"zadań i\u00a0środowisk operacyjnych. Katalog to punkt wyjścia —\u00a0jeśli potrzebujesz " +
			"czegoś spoza listy, rozpoczniemy nowy projekt w\u00a0oparciu o\u00a0Twoje wymagania.",
		Groups: []CatalogGroup{
			{
				Label: "Klasa I\u00a0- Płatowce",
				Items: []CatalogItem{
					{ID: "kobuz", Name: "Kobuz", Code: "EA-F1", Description: "Zwrotne latające skrzydło do szybkiej reakcji na wykryte zagrożenie."},
					{ID: "kania", Name: "Kania", Code: "EA-F2", Description: "Klasyczna platforma stałopłatowa do długotrwałego monitoringu przestrzeni i\u00a0misji ISR."},
					{ID: "jerzyk", Name: "Jerzyk", Code: "EA-F3", Description: "Kompaktowe latające skrzydło składane do rozmiaru plecaka. Przeznaczone do monitoringu i\u00a0patrolowania terenu."},
				},
			},
			{
				Label: "Klasa II - VTOL",
				Items: []CatalogItem{
					// {Name: "EA-V1", Description: "VTOL hybrydowy - start pionowy, przelot poziomy, bez pasa startowego."},
					// {Name: "EA-V2", Description: "Tilt-rotor przeznaczony do długotrwałych misji patrolowych."},
					{ID: "jerzyk-v", Name: "Jerzyk V", Code: "EA-V3", Description: "Zmodyfikowana platforma Jerzyk ze\u00a0wzmocnionym napędem umożliwiającym pionowy start."},
				},
			},
			{
				Label: "Klasa III - Wielowirnikowce",
				Families: []CatalogFamily{
					{
						ID:    "trudny-teren",
						Label: "Do pracy w\u00a0trudnym terenie",
						Intro: "Bezpieczeństwo i\u00a0nieprzerwana kontrola operacyjna z\u00a0trudnego terenu.",
						Items: []CatalogItem{
							{ID: "sowa", Name: "Sowa", Code: "EA-M3", Description: "Mikro wielowirnikowiec do operacji wewnątrz budynków.", NewUntil: badgeUntil},
							{ID: "kozica", Name: "Kozica", Code: "EA-M2", Description: "Zwrotny quadcopter FPV do szybkich operacji w\u00a0trudno dostępnym terenie."},
							{ID: "halny", Name: "Halny", Description: "Większy wielowirnikowiec projektowany do wykrywania ognisk pożarów lasów.", NewUntil: badgeUntil},
						},
					},
					{
						ID:    "ladunek",
						Label: "Do przenoszenia ładunku",
						Items: []CatalogItem{
							{ID: "bocian", Name: "Bocian", Code: "EA-M1", Description: "Quadcopter o\u00a0rozpiętości 65\u00a0cm przystosowany do przenoszenia ładunku do 2\u00a0kg."},
						},
					},
				},
			},
		},
	},

	Scenarios: ScenariosPageData{
		Heading:   "Scenariusze",
		Tagline:   "Nie sprzedajemy dronów. Rozwiązujemy konkretne problemy.",
		Statement: "Gdy inni osiągają granice możliwości, my dopiero wkraczamy do akcji.",
		Lead: "Systemy bezzałogowe Eagle Aerospace projektowane są z\u00a0myślą o\u00a0operacjach, " +
			"w\u00a0których kluczowe znaczenie ma precyzja, zasięg oraz bezpieczeństwo ludzi. " +
			"Wspierają służby w\u00a0środowiskach o\u00a0podwyższonym stopniu ryzyka.",
		Scenarios: []ScenarioCard{
			{
				Title: "Wykrywanie ognisk pożarów lasów",
				Text: "Każda minuta zwłoki to większy obszar objęty ogniem. Halny jest projektowany do " +
					"lotów nad kompleksami leśnymi i\u00a0wskazywania ognisk z\u00a0powietrza. Służby kierują " +
					"siły tam, gdzie są potrzebne, zanim pożar się rozprzestrzeni.",
				Platforms: []Link{{Href: "/pl/hangar#halny", Label: "Halny"}},
			},
			{
				Title: "Rozpoznanie wnętrz budynków",
				Text: "Zadymiona hala czy częściowo zawalony budynek to miejsca, do których nie wysyła się " +
					"ludzi na ślepo. Sowa, mikro wielowirnikowiec do operacji wewnątrz budynków, wlatuje " +
					"pierwsza. Decyzja o\u00a0wejściu zapada na podstawie obrazu, a\u00a0nie domysłów.",
				Platforms: []Link{{Href: "/pl/hangar#sowa", Label: "Sowa"}},
			},
			{
				Title: "Poszukiwania w\u00a0górach",
				Text: "W\u00a0górach liczy się czas, a\u00a0teren spowalnia każdą grupę poszukiwawczą. Jerzyk " +
					"składa się do rozmiaru plecaka i\u00a0trafia w\u00a0teren razem z\u00a0zespołem, a\u00a0zwrotna " +
					"Kozica sięga miejsc trudno dostępnych z\u00a0ziemi. Obszar poszukiwań można sprawdzić " +
					"z\u00a0powietrza, zanim dotrą do niego ratownicy.",
				Platforms: []Link{{Href: "/pl/hangar#jerzyk", Label: "Jerzyk"}, {Href: "/pl/hangar#kozica", Label: "Kozica"}},
			},
			{
				Title: "Zarządzanie kryzysowe przy powodziach",
				Text: "Sztab potrzebuje aktualnego obrazu: gdzie puścił wał, które drogi są przejezdne, " +
					"gdzie czekają ludzie. Kania jest projektowana do długotrwałego monitoringu dużych " +
					"obszarów, a\u00a0Kobuz do szybkiej reakcji na zgłoszone zagrożenie. Decyzje zapadają " +
					"na podstawie bieżących danych z\u00a0powietrza.",
				Platforms: []Link{{Href: "/pl/hangar#kania", Label: "Kania"}, {Href: "/pl/hangar#kobuz", Label: "Kobuz"}},
			},
			{
				Title: "Transport pilnych ładunków",
				Text: "Gdy droga jest zalana, zablokowana albo jej po prostu nie ma, pilny sprzęt musi " +
					"dotrzeć inaczej. Bocian jest projektowany do przenoszenia ładunku do 2\u00a0kg —\u00a0" +
					"np. apteczki, leków czy sprzętu medycznego. Pomoc trafia na miejsce bez czekania, " +
					"aż teren stanie się przejezdny.",
				Platforms: []Link{{Href: "/pl/hangar#bocian", Label: "Bocian"}},
			},
			{
				Title: "Ochrona infrastruktury krytycznej",
				Text: "Linie przesyłowe, rurociągi i\u00a0obiekty energetyczne ciągną się kilometrami, " +
					"a\u00a0patrol naziemny nie jest w\u00a0stanie być wszędzie. Kania jest projektowana " +
					"do długotrwałego monitoringu przestrzeni, a\u00a0Jerzyk do patrolowania terenu. " +
					"Operator obiektu zyskuje regularny podgląd z\u00a0powietrza i\u00a0szybciej reaguje na naruszenia.",
				Platforms: []Link{{Href: "/pl/hangar#kania", Label: "Kania"}, {Href: "/pl/hangar#jerzyk", Label: "Jerzyk"}},
			},
			{
				Title: "Monitoring środowiska",
				Text: "Obszary chronione, zbiorniki wodne i\u00a0tereny poprzemysłowe wymagają regularnej " +
					"obserwacji, często w\u00a0miejscach trudno dostępnych z\u00a0ziemi. Kania jest projektowana " +
					"do długotrwałych lotów nad dużymi obszarami. Instytucje odpowiedzialne za środowisko " +
					"szybciej wychwytują zanieczyszczenia i\u00a0zmiany w\u00a0krajobrazie.",
				Platforms: []Link{{Href: "/pl/hangar#kania", Label: "Kania"}},
			},
			{
				Title: "Inspekcje techniczne",
				Text: "Przegląd mostu, komina czy linii energetycznej oznacza zwykle rusztowania, ekipy " +
					"wspinaczkowe i\u00a0przestój obiektu. Dron wykonuje oględziny z\u00a0powietrza, bez " +
					"ryzyka dla ludzi i\u00a0bez przerywania pracy instalacji. Zarządca otrzymuje " +
					"dokumentację stanu technicznego bez angażowania ekip wysokościowych.",
			},
		},
	},

	News: NewsPageData{
		Heading:   "Aktualności",
		Tagline:   "Co nowego w\u00a0hangarze",
		Lead:      "Nowe moduły, nowe projekty i\u00a0ukończone prace —\u00a0od najnowszych.",
		EmptyText: "Pierwsze wpisy pojawią się wkrótce.",
		Entries: []NewsEntry{
			{
				ID:    "eagleedu-start",
				Date:  mustDate("2026-12-01"), // [UZUPEŁNIJ: prawdziwa data uruchomienia EagleEDU]
				Kind:  NewsProject,
				Title: "Startuje program EagleEDU",
				Text: "Rozpoczynamy program EagleEDU we\u00a0współpracy z\u00a0Politechniką Rzeszowską. " +
					"[UZUPEŁNIJ: cel programu, 1–2 zdania]",
				Link: Link{Href: "/pl/programs#eagleedu", Label: "Zobacz program"},
			},
			{
				ID:    "eagleai-start",
				Date:  mustDate("2026-12-01"), // [UZUPEŁNIJ: prawdziwa data uruchomienia EagleAI]
				Kind:  NewsProject,
				Title: "Startuje program EagleAI",
				Text: "Rozpoczynamy program EagleAI we\u00a0współpracy z\u00a0Politechniką Warszawską. " +
					"[UZUPEŁNIJ: cel programu, 1–2 zdania]",
				Link: Link{Href: "/pl/programs#eagleai", Label: "Zobacz program"},
			},
		},
	},

	Programs: ProgramsPageData{
		Heading: "Programy",
		Tagline: "Przemysł i\u00a0nauka we\u00a0wspólnej przestrzeni powietrznej",
		Lead: "Eagle Aerospace rozwija się we\u00a0współpracy ze\u00a0środowiskiem akademickim. " +
			"Programy z\u00a0uczelniami technicznymi pozwalają nam łączyć najnowsze wyniki badań " +
			"z\u00a0praktycznym projektowaniem systemów bezzałogowych. Oba programy są na wczesnym etapie.",
		Programs: []Program{
			{
				ID:       "eagleedu",
				Name:     "EagleEDU",
				Partner:  "Politechnika Rzeszowska",
				Status:   "Faza początkowa",
				Text:     "[UZUPEŁNIJ: cel programu EagleEDU, 1–2 zdania]",
				NewUntil: badgeUntil,
			},
			{
				ID:       "eagleai",
				Name:     "EagleAI",
				Partner:  "Politechnika Warszawska",
				Status:   "Faza początkowa",
				Text:     "[UZUPEŁNIJ: cel programu EagleAI, 1–2 zdania]",
				NewUntil: badgeUntil,
			},
		},
		CTAText:   "Chcesz dołączyć do programu albo zaproponować wspólne badania?",
		CTAButton: "Nawiąż łączność",
	},

	Projects: ProjectsPageData{
		Heading: "Realizacje",
		Tagline: "Od prototypu do zadania w\u00a0terenie",
		Lead: "Tu pokażemy, jak nasze platformy pracują poza warsztatem: wdrożenia u\u00a0klientów, " +
			"testy w\u00a0terenie i\u00a0projekty budowane na zamówienie.",
		ConceptHeading: "Co tu znajdziesz",
		Concept: []MediaCard{
			{
				Title: "Wdrożenia",
				Text:  "Platformy przekazane do pracy u\u00a0klienta: jakie zadanie rozwiązują, w\u00a0jakich warunkach działają i\u00a0co zmieniły w\u00a0pracy zespołu.",
			},
			{
				Title: "Testy w\u00a0terenie",
				Text:  "Próby poza laboratorium: warunki, przebieg i\u00a0wnioski, które wracają do konstrukcji.",
			},
			{
				Title: "Projekty na zamówienie",
				Text:  "Maszyny budowane wokół konkretnych wymagań —\u00a0od założeń po gotową platformę.",
			},
		},
		EmptyHeading: "Pierwsze realizacje wkrótce",
		EmptyText: "Opiszemy je tutaj, gdy będziemy mogli pokazać konkretne wyniki. Jeśli masz " +
			"zadanie, które może stać się jedną z\u00a0nich, porozmawiajmy.",
		CTAButton: "Nawiąż łączność",
	},

	Crew: CrewPageData{
		Heading: "Za sterami",
		Tagline: "Pasja to za małe słowo. Nazywamy to obsesją na punkcie jakości.",
		Lead: "Eagle Aerospace to zespół inżynierów, konstruktorów i\u00a0specjalistów, dla których " +
			"bezzałogowe systemy powietrzne to nie branża —\u00a0to pasja przekuta w\u00a0zawód. " +
			"Jako startup zachowujemy pełną elastyczność i\u00a0zaangażowanie. Każdy projekt jest " +
			"dla nas ważny, każdy klient ma bezpośredni kontakt z\u00a0zespołem.",
		Team: []TeamMember{
			{Name: "Grzegorz Trzęsień", Role: "Aviation Systems Engineer", Bio: "Mechanika lotu, planowanie misji, koncepcja systemu"},
			{Name: "Filip Starzyński", Role: "Aviation Systems Engineer", Bio: "Specjalista od aerodynamiki i\u00a0analiz numerycznych, obróbka CNC, prototypowanie"},
			{Name: "Aleksander Słomka", Role: "Software Engineer", Bio: "Systemy pokładowe, łącza danych i\u00a0autopiloty."},
			{Name: "Jędrzej Srebrzyński", Role: "Aviation Systems Engineer", Bio: "Koncepcja systemu, integracja komponentów"},
			{Name: "Kajetan Ostrowski", Role: "Aviation Systems Engineer", Bio: "Projektowanie CAD, prototypowanie, relacje z\u00a0partnerami"},
		},
	},

	Contact: ContactPageData{
		Heading: "Nawiąż łączność",
		Tagline: "Bezpośredni kontakt z\u00a0zespołem inżynierskim",
		Lead: "Masz pytanie o\u00a0konkretną platformę, chcesz omówić wymagania projektu lub po " +
			"prostu sprawdzić, czy jesteśmy właściwym partnerem —\u00a0napisz lub zadzwoń. " +
			"Rozmawiasz bezpośrednio z\u00a0inżynierami. Znajdziesz nas w\u00a0Rzeszowie, " +
			"w\u00a0sercu polskiego przemysłu lotniczego.",
		Topics: []string{
			"Zapytanie o\u00a0konkretną platformę",
			"Nowy projekt",
			"Współpraca badawcza",
			"Inne",
		},
		ContactInfo: ContactInfoBlock{
			Email:   "biuro@eagleaero.space",
			Phone:   "+48 883 550 701",
			Address: []string{"ul. Słowackiego 7A/7 35-060 Rzeszów, Polska"},
			KRS:     "0001212701",
			NIP:     "8172223670",
			REGON:   "543537700",
		},
		Labels: ContactLabels{
			HoneypotLabel:    "Strona",
			Name:             "Imię i\u00a0nazwisko",
			Org:              "Instytucja / Organizacja",
			Email:            "Adres e-mail",
			Phone:            "Telefon",
			Topic:            "Temat",
			Message:          "Wiadomość",
			TopicPlaceholder: "Wybierz temat",
			Submit:           "Wyślij wiadomość",
			AsideTitle:       "Kontakt bezpośredni",
			EmailLabel:       "E-mail",
			PhoneLabel:       "Telefon",
			AddressLabel:     "Adres",
			CompanyLabel:     "Dane firmy",
		},
	},
})
