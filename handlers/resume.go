package handlers

import (
	"html/template"
	"net/http"
	"os"
	"strings"

	"github.com/lditzel94/resume-portfolio/models"
	"gopkg.in/yaml.v3"
)

func loadResume(path string) (*models.Resume, error) {
	f, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var r models.Resume
	if err := yaml.Unmarshal(f, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

// ResumePage is the view model for the printable resume. Resume holds the
// data already localized for Lang; T holds the static strings.
type ResumePage struct {
	Resume *models.Resume
	T      *models.I18nResume
	Lang   string
}

var esMonths = strings.NewReplacer(
	"January", "Enero", "February", "Febrero", "March", "Marzo", "April", "Abril",
	"May", "Mayo", "June", "Junio", "July", "Julio", "August", "Agosto",
	"September", "Septiembre", "October", "Octubre", "November", "Noviembre", "December", "Diciembre",
)

func localizeDate(lang, s string) string {
	if lang == "es" {
		return esMonths.Replace(s)
	}
	return s
}

// localizeResume returns a copy of r with translated bullets, dates and terms.
// Experience bullets come from the i18n file by index (same convention as the
// portfolio); any other text is translated only when listed in T.Terms.
func localizeResume(r *models.Resume, t *models.I18n, lang string) *models.Resume {
	tr := func(s string) string {
		if v, ok := t.Resume.Terms[s]; ok && v != "" {
			return v
		}
		return s
	}

	out := *r
	out.Experience = make([]models.Experience, len(r.Experience))
	for i, xp := range r.Experience {
		if i < len(t.Experience.Bullets) && len(t.Experience.Bullets[i]) > 0 {
			xp.Bullets = t.Experience.Bullets[i]
		}
		xp.Start = localizeDate(lang, xp.Start)
		xp.End = localizeDate(lang, xp.End)
		out.Experience[i] = xp
	}

	out.Skills = make([]models.SkillGroup, len(r.Skills))
	for i, g := range r.Skills {
		g.Category = tr(g.Category)
		out.Skills[i] = g
	}

	out.Projects = make([]models.Project, len(r.Projects))
	for i, p := range r.Projects {
		p.Description = tr(p.Description)
		out.Projects[i] = p
	}

	out.Education = make([]models.Education, len(r.Education))
	for i, e := range r.Education {
		e.Field = tr(e.Field)
		out.Education[i] = e
	}

	out.Languages = make([]models.Language, len(r.Languages))
	for i, l := range r.Languages {
		l.Name = tr(l.Name)
		out.Languages[i] = l
	}

	out.Meta.Title = t.Resume.Headline
	out.Meta.Summary = t.Resume.Summary
	return &out
}

func ResumeHandler(dataPath, i18nDir, tmplDir string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resume, err := loadResume(dataPath)
		if err != nil {
			http.Error(w, "failed to load resume data", http.StatusInternalServerError)
			return
		}
		lang := getLang(r)
		t18n, err := loadI18n(i18nDir, lang)
		if err != nil {
			http.Error(w, "failed to load translations", http.StatusInternalServerError)
			return
		}

		terms := t18n.Resume.Terms
		funcs := template.FuncMap{
			"level": func(n int) string {
				label := "Intermediate"
				switch {
				case n >= 95:
					label = "Native"
				case n >= 80:
					label = "Advanced"
				}
				if v, ok := terms[label]; ok {
					return v
				}
				return label
			},
		}

		t, err := template.New("").Funcs(funcs).ParseFiles(
			tmplDir+"/layout.html",
			tmplDir+"/resume.html",
			tmplDir+"/partials/experience.html",
			tmplDir+"/partials/education.html",
			tmplDir+"/partials/skills.html",
		)
		if err != nil {
			http.Error(w, "failed to parse templates: "+err.Error(), http.StatusInternalServerError)
			return
		}

		page := &ResumePage{
			Resume: localizeResume(resume, t18n, lang),
			T:      &t18n.Resume,
			Lang:   lang,
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := t.ExecuteTemplate(w, "layout", page); err != nil {
			http.Error(w, "template execution failed: "+err.Error(), http.StatusInternalServerError)
		}
	}
}
