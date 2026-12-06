package main

import (
	"html/template"
	"io/fs"
	"log"
	"os"
	"path"
	"path/filepath"
	"strings"
)

func main() {
	if err := build(); err != nil {
		log.Fatal(err)
	}
}

type sitePage struct {
	pageData
	File, Heading, Canonical, Alternate, AlternateCanonical, AssetPrefix string
}

func build() error {
	pages, err := template.ParseFiles("site/head.html", "site/home.html")
	if err != nil {
		return err
	}
	if err := os.MkdirAll("dist/en", 0755); err != nil {
		return err
	}
	for _, locale := range []struct {
		dir, other, assetPrefix string
		content, translated     pageData
	}{
		{"", "en", "", pt, en},
		{"en", "", "../", en, pt},
	} {
		for i, link := range locale.content.Navigation {
			otherFile := locale.translated.Navigation[i].File
			page := sitePage{
				pageData: locale.content,
				File:     link.File, Heading: link.Label, AssetPrefix: locale.assetPrefix,
				Canonical:          canonicalURL(locale.dir, link.File),
				Alternate:          locale.assetPrefix + path.Join(locale.other, otherFile),
				AlternateCanonical: canonicalURL(locale.other, otherFile),
			}
			if err := render(pages, filepath.Join("dist", locale.dir, link.File), page); err != nil {
				return err
			}
		}
	}
	notFound, err := os.ReadFile("site/404.html")
	if err != nil {
		return err
	}
	if err := os.WriteFile("dist/404.html", notFound, 0644); err != nil {
		return err
	}
	return fs.WalkDir(os.DirFS("static"), ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join("dist", "static", path)
		if entry.IsDir() {
			return os.MkdirAll(target, 0755)
		}
		data, err := os.ReadFile(filepath.Join("static", path))
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0644)
	})
}

func canonicalURL(dir, file string) string {
	const origin = "https://robsonuszacki.dev/"
	prefix := origin
	if dir != "" {
		prefix += dir + "/"
	}
	if file == "index.html" {
		return prefix
	}
	return prefix + strings.TrimSuffix(file, ".html")
}

func render(pages *template.Template, path string, page sitePage) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := pages.ExecuteTemplate(file, "Page", page); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}
