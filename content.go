package main

const (
	portfolioRepository = "https://github.com/RobsonUszacki/portfolio-go"
	hexmapRepository    = "https://github.com/RobsonUszacki/hexmap-biomas-tcc"
	hexmapSite          = "https://hexmap.robsonuszacki.dev/"
	raffleRepository    = "https://github.com/RobsonUszacki/raffle_system"
	raffleSite          = "https://raffle-system-2vx6.onrender.com/"
	pucrsName           = "Pontifícia Universidade Católica do Rio Grande do Sul"
	ifsulName           = "Instituto Federal de Educação, Ciência e Tecnologia Sul-rio-grandense"
)

type project struct {
	Slug, Name, Summary, Description, Image, ImageAlt, RepositoryURL, SiteURL string
	Technologies                                                              []string
	Featured                                                                  bool
}

type navLink struct {
	File, Label string
}

type pageData struct {
	Lang, OtherLang, OtherLabel                                                           string
	Skip, Role, HomeIntro, Education, Details, Technologies, Portrait, Credit             string
	NavLabel, LanguageLabel, Greeting, Featured, AllProjects                              string
	Summary, ExperienceTitle, Position, Period, SkillsTitle, CoursesTitle, LanguagesTitle string
	ProjectIntro, Repository, LiveSite, Screenshot, ContactIntro                          string
	Navigation                                                                            []navLink
	Bullets, Courses, Languages                                                           []string
	Skills                                                                                []skill
	Training                                                                              []training
	Projects                                                                              []project
}

type skill struct {
	Label, Items string
}

type training struct {
	School, SchoolName, Course, Period string
}

var pt = pageData{
	Lang: "pt-BR", OtherLang: "en", OtherLabel: "EN",
	Skip: "Pular para o conteúdo", Role: "Desenvolvedor Fullstack",
	Education: "Formação", Details: "Ver detalhes", Technologies: "Tecnologias",
	Portrait: "Retrato de Robson Uszacki", Credit: "Desenvolvido por Robson Uszacki.",
	Navigation: []navLink{
		{"index.html", "Início"}, {"curriculo.html", "Currículo"},
		{"projetos.html", "Projetos"}, {"contato.html", "Contato"},
	},
	NavLabel: "Navegação principal", LanguageLabel: "Read in English",
	Greeting:  "Olá, eu sou o",
	HomeIntro: "Uso agentes de código para acelerar o desenvolvimento de aplicações web e reduzir o trabalho repetitivo. Assim, ganho tempo para testar ideias e melhorar a experiência de quem usa o produto.",
	Featured:  "Projetos em destaque", AllProjects: "Ver projetos",
	Summary:         "Desenvolvedor fullstack com experiência em aplicações Java, Spring Boot, Angular e MongoDB. Trabalho com funcionalidades de ponta a ponta, modernização de sistemas legados, investigação de bugs e testes.",
	ExperienceTitle: "Experiência", Position: "Estagiário em Desenvolvimento Fullstack", Period: "Março de 2025 – atual",
	SkillsTitle: "Competências técnicas", CoursesTitle: "Cursos", LanguagesTitle: "Idiomas",
	ProjectIntro: "Projetos acadêmicos e pessoais em desenvolvimento de software, da geração procedural de mapas a aplicações web e APIs.",
	Repository:   "Código no GitHub", LiveSite: "Abrir site", Screenshot: "Ver captura",
	ContactIntro: "Quer conversar sobre uma vaga, um projeto ou desenvolvimento de software? Você pode me encontrar por aqui.",
	Bullets: []string{
		"Desenvolvo funcionalidades completas, da persistência de dados e APIs REST em Java e Spring Boot à integração com interfaces Angular.",
		"Investigo bugs em fluxos que passam pelo Angular, pelas APIs Java e Spring Boot e pelo MongoDB. Reproduzo o problema e identifico a causa. Escrevo e executo testes para validar a correção.",
		"Uso Claude Code para rastrear fluxos no código legado, explorar opções de implementação e levantar casos de teste. Reviso as alterações sugeridas e executo os testes antes de concluir a tarefa.",
		"Refatoro e modernizo sistemas legados para facilitar a manutenção e a evolução do código.",
		"Participo de revisões de código.",
		"Iniciei o estágio em março de 2025 na Dev Academy, com formação prática em desenvolvimento de software, arquitetura e métodos ágeis.",
	},
	Skills: []skill{
		{"Back-end", "Java, Spring Boot, Go com Chi e Gin, APIs REST, OpenAPI, OAuth 2.0"},
		{"Front-end", "Angular, React, TypeScript, JavaScript, HTML, CSS"},
		{"Banco de dados", "MongoDB, PostgreSQL, SQLite, SQL"},
		{"Testes", "JUnit, Mockito, Vitest, Playwright, TDD"},
		{"Ferramentas e entrega", "Git, GitHub Actions, Docker, Docker Compose, Cloudflare Workers, Maven, Gradle"},
		{"Outras linguagens e desktop", "C#, Python, Rust com Tauri"},
		{"Práticas", "Revisão de código, Scrum, padrões de projeto e desenvolvimento assistido por IA"},
	},
	Training: []training{
		{"PUCRS", pucrsName, "Bacharelado em Ciência da Computação", "2022 – 2026"},
		{"IFSul", ifsulName, "Técnico em Automação Industrial", "2017 – 2021"},
	},
	Courses: []string{
		"Alura (2025) — Desenvolvimento de APIs REST em Java com Spring Boot 3.",
		"Alura (2024) — Java 17, lambdas e streams, Spring Data JPA e integração de APIs com o front-end.",
		"Alura (2024) — Go para aplicações web, APIs REST com Gin, validações e testes.",
		"Alura (2024) — HTML e CSS, Flexbox, responsividade mobile-first e publicação de projetos.",
		"Alura (2024) — Fundamentos e recursos avançados de C, C++ e STL.",
		"CWI Crescer (2024) — POO, desenvolvimento web e SQL.",
		"Curso em Vídeo (2022) — Python 3.",
	},
	Languages: []string{"Português fluente", "Inglês avançado"},
	Projects: []project{
		{Slug: "mapa-hexagonal-de-biomas", Name: "Mapa Hexagonal de Biomas", Featured: true,
			Summary:     "TCC em Ciência da Computação na PUCRS. Ferramenta para gerar e editar mapas de biomas para RPG de mesa.",
			Description: "Desenvolvi uma ferramenta que gera mapas em uma grade hexagonal. A API em Go usa campos de ruído, altitude, temperatura, umidade e restrições de vizinhança para definir os biomas. Na interface em React e TypeScript, é possível pintar células, marcar regiões que devem permanecer intactas e regenerar apenas a área selecionada. A captura mostra um mapa gerado na aplicação.",
			Image:       "project-mapa-biomas.webp", ImageAlt: "Mapa gerado na aplicação, com costa, floresta, montanhas nevadas e rios ao lado dos controles de geração.",
			RepositoryURL: hexmapRepository, SiteURL: hexmapSite,
			Technologies: []string{"Go", "React", "TypeScript"}},
		{Slug: "ficha-tormenta20", Name: "FichaTormenta20", Featured: true,
			Summary:     "Ficha interativa para RPG de mesa, com edição de atributos, perícias, poderes e inventário.",
			Description: "Desenvolvi a interface em Angular e a API em Go com Gin. A API consulta o catálogo, valida as escolhas do personagem e calcula valores derivados da ficha. O navegador salva o estado localmente e permite importar e exportar a ficha em JSON. A captura usa Íris do Vale, uma personagem fictícia, com itens criados para esta demonstração.",
			Image:       "project-ficha-tormenta20.webp", ImageAlt: "Ficha fictícia de Íris do Vale, com atributos e a aba de inventário aberta.",
			Technologies: []string{"Angular", "TypeScript", "Go", "Gin"}},
		{Name: "Portfólio", Summary: "Portfólio pessoal com páginas geradas estaticamente.",
			Description: "Criei a versão original com templates Go e migrei a renderização para o build para eliminar a espera pelo servidor.",
			Slug:        "portfolio", Image: "project-portfolio.png", RepositoryURL: portfolioRepository,
			Technologies: []string{"Go", "HTML", "CSS"}},
		{Name: "Sistema de Sorteios", Summary: "API e interface para registrar apostas e realizar sorteios.",
			Description: "Implementei o cadastro de apostas, o processamento do sorteio e uma interface web ligada à API REST.",
			Slug:        "raffle-system", Image: "project-raffle-system.png", RepositoryURL: raffleRepository, SiteURL: raffleSite,
			Technologies: []string{"Go", "HTML", "CSS"}},
	},
}

var en = pageData{
	Lang: "en", OtherLang: "pt-BR", OtherLabel: "PT",
	Skip: "Skip to content", Role: "Full-Stack Developer",
	Education: "Education", Details: "Show details", Technologies: "Technologies",
	Portrait: "Portrait of Robson Uszacki", Credit: "Built by Robson Uszacki.",
	Navigation: []navLink{
		{"index.html", "Home"}, {"resume.html", "Résumé"},
		{"projects.html", "Projects"}, {"contact.html", "Contact"},
	},
	NavLabel: "Main navigation", LanguageLabel: "Ler em português",
	Greeting:  "Hi, I’m",
	HomeIntro: "I use coding agents to build web applications faster and reduce repetitive work. That gives me more time to test ideas and improve the experience for the people using what I build.",
	Featured:  "Featured projects", AllProjects: "View projects",
	Summary:         "Full-stack developer with experience in applications built with Java, Spring Boot, Angular, and MongoDB. I work on end-to-end features, legacy system modernization, bug investigation, and testing.",
	ExperienceTitle: "Experience", Position: "Full-Stack Development Intern", Period: "March 2025 – present",
	SkillsTitle: "Technical skills", CoursesTitle: "Courses", LanguagesTitle: "Languages",
	ProjectIntro: "Academic and personal software projects, from procedural map generation to web apps and APIs.",
	Repository:   "Code on GitHub", LiveSite: "Open live site", Screenshot: "View screenshot",
	ContactIntro: "If you’d like to talk about a role, a project, or software development, here’s where to reach me.",
	Bullets: []string{
		"Build end-to-end features, from database persistence and REST APIs in Java and Spring Boot to Angular interfaces.",
		"Investigate bugs across Angular, Java and Spring Boot APIs, and MongoDB. Reproduce the issue, identify its cause, and write and run tests to verify the fix.",
		"Use Claude Code to trace flows through legacy code, explore implementation options, and identify test cases. Review the proposed changes and run the tests before completing the task.",
		"Refactor and modernize legacy systems to help the codebase stay maintainable and extensible.",
		"Take part in code reviews.",
		"Started my internship in March 2025 through Dev Academy, a hands-on program in software development, architecture, and agile methods.",
	},
	Skills: []skill{
		{"Back end", "Java, Spring Boot, Go with Chi and Gin, REST APIs, OpenAPI, OAuth 2.0"},
		{"Front end", "Angular, React, TypeScript, JavaScript, HTML, CSS"},
		{"Databases", "MongoDB, PostgreSQL, SQLite, SQL"},
		{"Testing", "JUnit, Mockito, Vitest, Playwright, TDD"},
		{"Tools and delivery", "Git, GitHub Actions, Docker, Docker Compose, Cloudflare Workers, Maven, Gradle"},
		{"Other languages and desktop", "C#, Python, Rust with Tauri"},
		{"Practices", "Code review, Scrum, design patterns, and AI-assisted development"},
	},
	Training: []training{
		{"PUCRS", pucrsName, "B.Sc. in Computer Science", "2022 – 2026"},
		{"IFSul", ifsulName, "Technical Diploma in Industrial Automation", "2017 – 2021"},
	},
	Courses: []string{
		"Alura (2025) — Building REST APIs in Java with Spring Boot 3.",
		"Alura (2024) — Java 17, lambda expressions and streams, Spring Data JPA, and front-end API integration.",
		"Alura (2024) — Web applications in Go, REST APIs with Gin, validation, and testing.",
		"Alura (2024) — HTML and CSS, Flexbox, mobile-first design, and project deployment.",
		"Alura (2024) — C fundamentals and advanced features, plus C++ and the STL.",
		"CWI Crescer (2024) — Object-oriented programming, web development, and SQL.",
		"Curso em Vídeo (2022) — Python 3.",
	},
	Languages: []string{"Portuguese: fluent", "English: advanced"},
	Projects: []project{
		{Slug: "mapa-hexagonal-de-biomas", Name: "Hex-Based Biome Map Generator", Featured: true,
			Summary:     "My undergraduate thesis in Computer Science at PUCRS. A tool for generating and editing biome maps for tabletop RPGs.",
			Description: "I built a tool that generates maps on a hex grid. The Go API combines noise fields, elevation, temperature, humidity, and neighbor constraints to assign biomes. The React and TypeScript interface lets users paint cells, protect existing regions, and regenerate only a selected area. The screenshot shows a map generated in the application.",
			Image:       "project-mapa-biomas.webp", ImageAlt: "Generated map showing coastline, forest, snowy mountains, and rivers next to the generation controls.",
			RepositoryURL: hexmapRepository, SiteURL: hexmapSite,
			Technologies: []string{"Go", "React", "TypeScript"}},
		{Slug: "ficha-tormenta20", Name: "FichaTormenta20", Featured: true,
			Summary:     "An interactive tabletop RPG character sheet for editing attributes, skills, powers, and inventory.",
			Description: "I built the Angular interface and a Go API using Gin. The API reads the catalog, validates character choices, and computes derived values. The browser saves the sheet locally and supports JSON imports and exports. The screenshot shows Íris do Vale, a fictional character with items created for this demo.",
			Image:       "project-ficha-tormenta20.webp", ImageAlt: "The fictional character sheet for Íris do Vale, showing attributes and the open inventory tab.",
			Technologies: []string{"Angular", "TypeScript", "Go", "Gin"}},
		{Name: "Portfolio", Summary: "Personal portfolio with statically generated pages.",
			Description: "I built the original site with Go templates and moved rendering to build time to remove server startup delays.",
			Slug:        "portfolio", Image: "project-portfolio.png", RepositoryURL: portfolioRepository,
			Technologies: []string{"Go", "HTML", "CSS"}},
		{Name: "Raffle System", Summary: "API and web interface for recording entries and running raffles.",
			Description: "I implemented entry registration, the draw logic, and a web interface connected to the REST API.",
			Slug:        "raffle-system", Image: "project-raffle-system.png", RepositoryURL: raffleRepository, SiteURL: raffleSite,
			Technologies: []string{"Go", "HTML", "CSS"}},
	},
}
