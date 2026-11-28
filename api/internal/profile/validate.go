package profile

import (
	"errors"
	"fmt"
)

// Validate checks the minimum a resume needs to be rendered.
func (p Profile) Validate() error {
	if p.Contact.FullName == "" {
		return errors.New("contact.fullName is required")
	}
	if len(p.Experience) == 0 && len(p.Projects) == 0 {
		return errors.New("add at least one experience or project")
	}
	for i, e := range p.Experience {
		if e.Start == "" {
			return fmt.Errorf("experience[%d] (%s) needs a start date", i, e.Company)
		}
	}
	return nil
}
