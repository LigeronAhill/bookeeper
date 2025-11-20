package models

import "fmt"

type Category struct {
	Text     string `xml:",chardata"`
	ID       string `xml:"id,attr"`
	ParentId string `xml:"parentId,attr"`
}

func (c Category) String() string {
	if c.ParentId == "" {
		return fmt.Sprintf("%s [%s]", c.Text, c.ID)
	}
	return fmt.Sprintf("%s [%s → %s]", c.Text, c.ID, c.ParentId)
}
