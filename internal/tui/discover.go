package tui

import (
	"embed"
	"encoding/json"
	"sort"
	"strings"
)

//go:embed catalog.json
var catalogFS embed.FS

type CatalogEntry struct {
	Name string `json:"name"`
	Desc string `json:"desc"`
	Cat  string `json:"cat"`
}

type CatalogCategory struct {
	Name  string
	Count int
}

var catalog []CatalogEntry
var catalogCategories []CatalogCategory

func init() {
	data, err := catalogFS.ReadFile("catalog.json")
	if err != nil {
		return
	}
	json.Unmarshal(data, &catalog)

	// Build category index
	counts := make(map[string]int)
	for _, e := range catalog {
		counts[e.Cat]++
	}
	for name, count := range counts {
		catalogCategories = append(catalogCategories, CatalogCategory{Name: name, Count: count})
	}
	sort.Slice(catalogCategories, func(i, j int) bool {
		return catalogCategories[i].Name < catalogCategories[j].Name
	})
}

// filterCatalog returns entries matching query across name and description.
func filterCatalog(query string) []CatalogEntry {
	if query == "" {
		return catalog
	}
	q := strings.ToLower(query)
	var results []CatalogEntry
	for _, e := range catalog {
		if strings.Contains(strings.ToLower(e.Name), q) ||
			strings.Contains(strings.ToLower(e.Desc), q) {
			results = append(results, e)
		}
	}
	return results
}

// filterCatalogByCategory returns entries in a specific category.
func filterCatalogByCategory(category string) []CatalogEntry {
	var results []CatalogEntry
	for _, e := range catalog {
		if e.Cat == category {
			results = append(results, e)
		}
	}
	return results
}

// countCatalogForCategory returns how many catalog tools match a th category name.
// Maps th category names to catalog category names.
func countCatalogForCategory(thCategory string) int {
	// Direct match
	count := 0
	cat := thCategory // th categories and catalog categories use the same names now
	for _, e := range catalog {
		if e.Cat == cat {
			count++
		}
	}
	return count
}
