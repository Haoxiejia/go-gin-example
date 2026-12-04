package cache

import (
	"strconv"
	"strings"
)

type Category struct {
	Name  string
	State int

	PageNum  int
	PageSize int
}

func (c *Category) GetCategoriesKey() string {
	keys := []string{CACHE_CATEGORY, "LIST"}
	if c.Name != "" {
		keys = append(keys, c.Name)
	}
	if c.State >= 0 {
		keys = append(keys, strconv.Itoa(c.State))
	}
	if c.PageNum > 0 {
		keys = append(keys, strconv.Itoa(c.PageNum))
	}
	if c.PageSize > 0 {
		keys = append(keys, strconv.Itoa(c.PageSize))
	}
	return strings.Join(keys, "_")
}
