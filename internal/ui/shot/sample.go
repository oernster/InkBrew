package shot

import (
	"time"

	"remarkablepro-common/domain/dates"

	"inkbrew/internal/application"
)

// shown is the coffee of the pictures: the one the approved drawings show.
const shown = "custom/turkey"

// nothing keeps no experiment.
type nothing struct{}

func (nothing) Read() (application.LaboratoryAt, error) { return application.LaboratoryAt{}, nil }
func (nothing) Write(application.LaboratoryAt) error    { return nil }

// Sample is the day of the pictures of the screens: the one whose coffee the approved drawings
// show.
func Sample() application.Own {
	return application.Own{Today: func() dates.Date { return dates.Date{Year: 2027, Month: time.March, Day: 12} }, Experiments: nothing{}}
}
