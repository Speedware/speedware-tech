package web

const isoCategory = "fenestra"

type productGroup struct {
	ID    string
	Items []string
}

var (
	productGroups = []productGroup{
		{"personal", []string{"finman", "nextgate", "mobility", "mate", "swid"}},
		{"b2b", []string{"anyscreen", "tandem", "fenestra"}},
		{"utils", []string{"calsync", "scrlog"}},
	}
	featured     = []string{"finman", "nextgate", "anyscreen", "mate"}
	ownApps      = []string{"anyscreen", "scrlog", "tandem", "fenestra"}
	productPages = map[string]string{"anyscreen": "Android TV, Web", "fenestra": "Linux"}
)

func productPath(id string) string {
	if _, ok := productPages[id]; ok {
		return "/products/" + id
	}
	return "/products#" + id
}
