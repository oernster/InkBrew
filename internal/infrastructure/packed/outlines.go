package packed

import (
	"errors"
	"fmt"

	"remarkablepro-common/infrastructure/countries"

	"inkbrew/internal/domain/growers"
)

// withOutlines is what was read with the map of the countries, each apart from the one that governs
// it, as FAO counts them.
func withOutlines(all All, err error) (All, error) {
	if err != nil {
		return all, err
	}
	of, err := countries.Load()
	if err != nil {
		return all, err
	}
	all.Outlines = of.Apart()
	return all, all.placed()
}

// placed finds the countries that say they have an outline and have none.
func (a All) placed() error {
	var wrong []error
	for _, c := range a.Growers.Where(func(c *growers.Country) bool { return c.Outline && a.Outlines.Land(c.ID) == nil }) {
		wrong = append(wrong, fmt.Errorf("%w: %s has no outline", ErrData, c.Name))
	}
	return errors.Join(wrong...)
}
