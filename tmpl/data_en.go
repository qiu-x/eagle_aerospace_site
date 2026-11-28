package tmpl

// Structure must mirror data_pl.go one-to-one (same items, IDs and order);
// TestLanguageParity enforces it.

var siteEN = finalize(SiteData{
	NavItems: []NavItem{
		{Label: "Hangar", Href: "/en/hangar", Key: "hangar"},
		{Label: "Scenarios", Href: "/en/scenarios", Key: "scenarios"},
		{Label: "Projects", Href: "/en/projects", Key: "projects"},
		{Label: "Programs", Href: "/en/programs", Key: "programs"},
		{Label: "News", Href: "/en/news", Key: "news"},
		{Label: "Crew", Href: "/en/crew", Key: "crew"},
		{Label: "Get in touch", Href: "/en/contact", Key: "contact"},
	},

	Strings: map[string]string{
		"nav.toggle_open":         "Open menu",
		"nav.toggle_close":        "Close menu",
		"nav.lang_label":          "Choose language",
		"footer.about":            "Polish unmanned aerial systems, designed and built locally in Rzeszów.",
		"footer.nav_title":        "Navigation",
		"footer.contact_title":    "Contact",
		"footer.copyright":        "© Eagle Aerospace · All rights reserved",
		"flash.contact_success":   "Thank you. Your message reached our team - we'll get back to you as soon as possible.",
		"flash.contact_error":     "Please review the highlighted fields and try again.",
		"err.contact.name":        "Please provide your full name.",
		"err.contact.email_req":   "Please provide an email address.",
		"err.contact.email_inv":   "Please provide a valid email address.",
		"err.contact.topic":       "Choose a subject for your enquiry.",
		"err.contact.message_req": "Please write a brief message.",
		"err.contact.message_min": "The message is too short - please outline what it concerns.",
		"badge.new":               "New",
		"news.kind.module":        "New module",
		"news.kind.project":       "New project",
		"news.kind.completed":     "Project completed",
		"scenario.platforms":      "Platforms",
		"program.partner":         "Partner",
	},

	Meta: map[string]PageMeta{
		"home": {
			Title:    "Eagle Aerospace - Unmanned Aerial Systems",
			MetaDesc: "Polish company designing unmanned aerial vehicles for the public sector, uniformed services and research institutions.",
		},
		"hangar": {
			Title:    "Hangar - Eagle Aerospace",
			MetaDesc: "Eagle Aerospace catalogue of unmanned platforms - fixed-wing, VTOL and multirotor aircraft for rough terrain and payload delivery.",
		},
		"scenarios": {
			Title:    "Scenarios - Eagle Aerospace",
			MetaDesc: "Wildfire detection, building interior reconnaissance, mountain search and rescue, floods and urgent payload delivery - use cases for Eagle Aerospace platforms in emergency services and the public sector.",
		},
		"news": {
			Title:    "News - Eagle Aerospace",
			MetaDesc: "New modules, new projects and completed work from the Eagle Aerospace team.",
		},
		"programs": {
			Title:    "Programs - Eagle Aerospace",
			MetaDesc: "Eagle Aerospace research programs run with technical universities: EagleEDU and EagleAI.",
		},
		"projects": {
			Title:    "Projects - Eagle Aerospace",
			MetaDesc: "Deployments, field tests and custom builds of Eagle Aerospace platforms.",
		},
		"crew": {
			Title:    "Crew - Eagle Aerospace",
			MetaDesc: "The engineering and design team behind Eagle Aerospace.",
		},
		"contact": {
			Title:    "Get in touch - Eagle Aerospace",
			MetaDesc: "Reach out to the Eagle Aerospace engineering team.",
		},
	},

	Home: HomePageData{
		Tagline: "Eagle Aerospace · Rzeszów",
		Heading: "Unmanned aerial systems for demanding environments.",
		Lead: "Eagle Aerospace designs and manufactures unmanned aerial vehicles for the " +
			"public sector, uniformed services and research institutions. We build them " +
			"from the ground up, for missions in difficult terrain and under demanding conditions.",
		CTACatalog: "Browse the platform catalogue",
		CTAContact: "Get in touch",
		Stats: []HomeStat{
			{Key: "Platform classes", Value: "Fixed-wing · VTOL · Multirotor"},
			{Key: "Engineering", Value: "Local, from the ground up"},
			{Key: "Location", Value: "Rzeszów · Aviation Valley"},
		},
		Statement:    "Standard drones stop where the real mission begins.",
		AreasEyebrow: "Application areas",
		AreasHeading: "What we build, and who it's for",
		AreasLead:    "Three primary directions our platforms are designed for.",
		Highlights: []MediaCard{
			{
				Title:   "Technical inspections",
				Text:    "Survey of linear infrastructure, bridges, power plants and industrial installations - without rope-access teams and without halting operations.",
				ImgPath: "/content/img/drone_scan.png",
				Alt:     "Drone inspecting an industrial installation",
			},
			{
				Title:   "Extended operations",
				Text:    "Multi-platform cooperation in a single mission: ground station, data link, coordination and real-time telemetry exchange.",
				ImgPath: "/content/img/map_network.png",
				Alt:     "Network of cooperating platforms over an operational area",
			},
			{
				Title:   "Mapping and reconnaissance",
				Text:    "High-resolution terrain scanning, photogrammetry and orthophoto maps. Data ready for downstream analysis in GIS and decision-support systems.",
				ImgPath: "/content/img/scan_terrain.png",
				Alt:     "Terrain mapping and data transmission network",
			},
		},
		LatestEyebrow: "News",
		LatestHeading: "Latest",
		LatestCTA:     "All news",
		CTABandText:   "We fly when others must stay grounded.",
		CTABandLead:   "Tell us about the mission - you'll talk directly to the engineers who design our platforms.",
		CTABandButton: "Get in touch",
	},

	Hangar: HangarPageData{
		Heading: "Hangar",
		Tagline: "We build aircraft with a job to do",
		Lead: "We offer a broad spectrum of unmanned platforms tailored to different mission " +
			"classes and operating environments. The catalogue is a starting point - if you " +
			"need something outside this list, we'll start a new project around your requirements.",
		Groups: []CatalogGroup{
			{
				Label: "Class I - Fixed-wing",
				Items: []CatalogItem{
					{ID: "kobuz", Name: "Kobuz", Code: "EA-F1", Description: "Agile flying wing for rapid response to detected threats."},
					{ID: "kania", Name: "Kania", Code: "EA-F2", Description: "Fixed-wing platform for long-endurance area monitoring and ISR missions."},
					{ID: "jerzyk", Name: "Jerzyk", Code: "EA-F3", Description: "Compact flying wing that folds down to backpack size. Designed for monitoring and area patrol."},
				},
			},
			{
				Label: "Class II - VTOL",
				Items: []CatalogItem{
					// {Name: "EA-V1", Description: "Hybrid VTOL - vertical take-off, horizontal cruise, no runway required."},
					// {Name: "EA-V2", Description: "Tilt-rotor designed for long-endurance patrol missions."},
					{ID: "jerzyk-v", Name: "Jerzyk V", Code: "EA-V3", Description: "Modified Jerzyk platform with reinforced propulsion enabling vertical take-off and landing."},
				},
			},
			{
				Label: "Class III - Multirotor",
				Families: []CatalogFamily{
					{
						ID:    "trudny-teren",
						Label: "Built for rough terrain",
						Intro: "Safety and unbroken operational control in the roughest terrain.",
						Items: []CatalogItem{
							{ID: "sowa", Name: "Sowa", Code: "EA-M3", Description: "Micro multirotor for indoor operations.", NewUntil: badgeUntil},
							{ID: "kozica", Name: "Kozica", Code: "EA-M2", Description: "Agile FPV quadcopter for fast operations in hard-to-reach terrain."},
							{ID: "halny", Name: "Halny", Description: "Larger multirotor designed to detect forest-fire hotspots.", NewUntil: badgeUntil},
						},
					},
					{
						ID:    "ladunek",
						Label: "Built to carry payload",
						Items: []CatalogItem{
							{ID: "bocian", Name: "Bocian", Code: "EA-M1", Description: "Quadcopter with a 65 cm diagonal, rated for payloads up to 2 kg."},
						},
					},
				},
			},
		},
	},

	Scenarios: ScenariosPageData{
		Heading:   "Scenarios",
		Tagline:   "We don't sell drones. We solve specific problems.",
		Statement: "Where others hit their limits, we're just getting started.",
		Lead: "Eagle Aerospace unmanned systems are designed for operations where precision, " +
			"range and human safety are critical. They support emergency services in " +
			"environments with elevated risk.",
		Scenarios: []ScenarioCard{
			{
				Title: "Wildfire hotspot detection",
				Text: "Every minute of delay means a larger area on fire. Halny is designed to fly over " +
					"forest areas and pinpoint hotspots from the air. Crews are sent where they are " +
					"needed before the fire spreads.",
				Platforms: []Link{{Href: "/en/hangar#halny", Label: "Halny"}},
			},
			{
				Title: "Building interior reconnaissance",
				Text: "A smoke-filled hall or a partly collapsed building is no place to send people in " +
					"blind. Sowa, a micro multirotor for indoor operations, goes in first. The decision " +
					"to enter is based on what the team sees, not on guesswork.",
				Platforms: []Link{{Href: "/en/hangar#sowa", Label: "Sowa"}},
			},
			{
				Title: "Mountain search and rescue",
				Text: "In the mountains time is critical, and the terrain slows every search team. Jerzyk " +
					"folds to backpack size and goes into the field with the team, while the agile Kozica " +
					"reaches places that are hard to access on foot. The search area can be checked from " +
					"the air before rescuers get there.",
				Platforms: []Link{{Href: "/en/hangar#jerzyk", Label: "Jerzyk"}, {Href: "/en/hangar#kozica", Label: "Kozica"}},
			},
			{
				Title: "Flood crisis management",
				Text: "The crisis team needs a current picture: where a levee has failed, which roads are " +
					"passable, where people are waiting. Kania is designed for long-endurance monitoring " +
					"of large areas, and Kobuz for rapid response to reported threats. Decisions are made " +
					"on live data from the air.",
				Platforms: []Link{{Href: "/en/hangar#kania", Label: "Kania"}, {Href: "/en/hangar#kobuz", Label: "Kobuz"}},
			},
			{
				Title: "Urgent payload delivery",
				Text: "When a road is flooded, blocked or simply not there, urgent equipment has to arrive " +
					"another way. Bocian is designed to carry payloads up to 2 kg - a first-aid kit, " +
					"medicine or medical equipment. Help arrives without waiting for the terrain to clear.",
				Platforms: []Link{{Href: "/en/hangar#bocian", Label: "Bocian"}},
			},
			{
				Title: "Critical infrastructure protection",
				Text: "Power lines, pipelines and energy sites stretch for kilometres, and a ground patrol " +
					"cannot be everywhere. Kania is designed for long-endurance area monitoring, and " +
					"Jerzyk for terrain patrol. The site operator gets a regular view from the air and " +
					"responds faster to intrusions.",
				Platforms: []Link{{Href: "/en/hangar#kania", Label: "Kania"}, {Href: "/en/hangar#jerzyk", Label: "Jerzyk"}},
			},
			{
				Title: "Environmental monitoring",
				Text: "Protected areas, reservoirs and post-industrial land need regular observation, " +
					"often in places that are hard to reach on foot. Kania is designed for long flights " +
					"over large areas. Environmental agencies spot pollution and landscape changes sooner.",
				Platforms: []Link{{Href: "/en/hangar#kania", Label: "Kania"}},
			},
			{
				Title: "Technical inspections",
				Text: "Inspecting a bridge, a chimney or a power line usually means scaffolding, rope-access " +
					"teams and downtime. A drone surveys the structure from the air, with no risk to people " +
					"and no interruption to operations. The asset owner gets condition documentation " +
					"without engaging work-at-height crews.",
			},
		},
	},

	News: NewsPageData{
		Heading:   "News",
		Tagline:   "What's new in the hangar",
		Lead:      "New modules, new projects and completed work - newest first.",
		EmptyText: "The first entries are coming soon.",
		Entries: []NewsEntry{
			{
				ID:    "eagleedu-start",
				Date:  mustDate("2026-12-01"), // [UZUPEŁNIJ: same date as data_pl.go]
				Kind:  NewsProject,
				Title: "EagleEDU program launches",
				Text: "We are launching the EagleEDU program together with Rzeszów University of Technology. " +
					"[UZUPEŁNIJ: program goal, 1–2 sentences]",
				Link: Link{Href: "/en/programs#eagleedu", Label: "See the program"},
			},
			{
				ID:    "eagleai-start",
				Date:  mustDate("2026-12-01"), // [UZUPEŁNIJ: same date as data_pl.go]
				Kind:  NewsProject,
				Title: "EagleAI program launches",
				Text: "We are launching the EagleAI program together with Warsaw University of Technology. " +
					"[UZUPEŁNIJ: program goal, 1–2 sentences]",
				Link: Link{Href: "/en/programs#eagleai", Label: "See the program"},
			},
		},
	},

	Programs: ProgramsPageData{
		Heading: "Programs",
		Tagline: "Industry and science sharing the same airspace",
		Lead: "Eagle Aerospace grows in cooperation with the academic community. Programs with " +
			"technical universities let us combine the latest research with hands-on design of " +
			"unmanned systems. Both programs are at an early stage.",
		Programs: []Program{
			{
				ID:       "eagleedu",
				Name:     "EagleEDU",
				Partner:  "Rzeszów University of Technology",
				Status:   "Early stage",
				Text:     "[UZUPEŁNIJ: EagleEDU program goal, 1–2 sentences]",
				NewUntil: badgeUntil,
			},
			{
				ID:       "eagleai",
				Name:     "EagleAI",
				Partner:  "Warsaw University of Technology",
				Status:   "Early stage",
				Text:     "[UZUPEŁNIJ: EagleAI program goal, 1–2 sentences]",
				NewUntil: badgeUntil,
			},
		},
		CTAText:   "Want to join a program or propose joint research?",
		CTAButton: "Get in touch",
	},

	Projects: ProjectsPageData{
		Heading: "Projects",
		Tagline: "From prototype to a job in the field",
		Lead: "This is where we'll show our platforms at work outside the workshop: client " +
			"deployments, field tests and custom builds.",
		ConceptHeading: "What you'll find here",
		Concept: []MediaCard{
			{
				Title: "Deployments",
				Text:  "Platforms handed over to clients: the problem they solve, the conditions they work in and what changed for the team.",
			},
			{
				Title: "Field tests",
				Text:  "Trials outside the lab: conditions, results and the lessons that feed back into the design.",
			},
			{
				Title: "Custom builds",
				Text:  "Aircraft built around specific requirements - from the first brief to a finished platform.",
			},
		},
		EmptyHeading: "First projects coming soon",
		EmptyText: "We'll describe them here once we can show concrete results. If you have a " +
			"mission that could become one of them, let's talk.",
		CTAButton: "Get in touch",
	},

	Crew: CrewPageData{
		Heading: "Crew",
		Tagline: "Passion is too small a word. We call it an obsession with quality.",
		Lead: "Eagle Aerospace is a team of engineers, designers and specialists for whom " +
			"unmanned aerial systems are not an industry - they are a passion turned into " +
			"a profession. As a startup we keep full flexibility and commitment. Every " +
			"project matters to us; every client talks to the team directly.",
		Team: []TeamMember{
			{Name: "Grzegorz Trzęsień", Role: "Aviation Systems Engineer", Bio: "Flight mechanics, mission planning, system concept."},
			{Name: "Filip Starzyński", Role: "Aviation Systems Engineer", Bio: "Aerodynamics and numerical analysis, CNC machining, prototyping."},
			{Name: "Aleksander Słomka", Role: "Software Engineer", Bio: "On-board systems, data links and autopilots."},
			{Name: "Jędrzej Srebrzyński", Role: "Aviation Systems Engineer", Bio: "System concept, component integration."},
			{Name: "Kajetan Ostrowski", Role: "Aviation Systems Engineer", Bio: "CAD design, prototyping, partner relations."},
		},
	},

	Contact: ContactPageData{
		Heading: "Get in touch",
		Tagline: "Direct contact with the engineering team",
		Lead: "Have a question about a specific platform, want to discuss project requirements " +
			"or simply check whether we're the right partner - write or call. You'll be " +
			"talking directly to engineers. You'll find us in Rzeszów, at the heart of the " +
			"Polish aerospace industry.",
		Topics: []string{
			"Enquiry about a specific platform",
			"New project",
			"Research cooperation",
			"Other",
		},
		ContactInfo: ContactInfoBlock{
			Email:   "biuro@eagleaero.space",
			Phone:   "+48 883 550 701",
			Address: []string{"ul. Słowackiego 7A/7 35-060 Rzeszów, Poland"},
			KRS:     "0001212701",
			NIP:     "8172223670",
			REGON:   "543537700",
		},
		Labels: ContactLabels{
			HoneypotLabel:    "Website",
			Name:             "Full name",
			Org:              "Institution / Organisation",
			Email:            "Email address",
			Phone:            "Phone",
			Topic:            "Subject",
			Message:          "Message",
			TopicPlaceholder: "Choose a subject",
			Submit:           "Send message",
			AsideTitle:       "Direct contact",
			EmailLabel:       "Email",
			PhoneLabel:       "Phone",
			AddressLabel:     "Address",
			CompanyLabel:     "Company info",
		},
	},
})
