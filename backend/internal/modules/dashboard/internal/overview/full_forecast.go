package overview

import (
	"time"

	"databasus-backend/internal/modules/storages"
)

const (
	// The same window and minimum Proxmox Backup Server uses for its "estimated full" date.
	forecastWindow          = 30 * 24 * time.Hour
	forecastRequiredSamples = 7

	// Beyond this the date says nothing useful, and far beyond it (about 292 years) the conversion to
	// time.Duration overflows and would wrap to a date in the past.
	forecastMaxHorizon = 10 * 365 * 24 * time.Hour
)

type FullForecastStatus string

const (
	FullForecastStatusNotApplicable FullForecastStatus = "NOT_APPLICABLE"
	FullForecastStatusCollecting    FullForecastStatus = "COLLECTING"
	FullForecastStatusFillingUp     FullForecastStatus = "FILLING_UP"
	FullForecastStatusNotFillingUp  FullForecastStatus = "NOT_FILLING_UP"
)

type FullForecast struct {
	Status FullForecastStatus
	// EstimatedFullAt is set only with FullForecastStatusFillingUp.
	EstimatedFullAt     *time.Time
	SampleCount         int
	RequiredSampleCount int
}

type forecastInput struct {
	Reading storages.SpaceReading
	// Samples go from the oldest to the newest.
	Samples []storages.SpaceSample
	Now     time.Time
}

// forecastFull extends the trend of the used share, not of the used bytes, so a disk that was enlarged
// within the window does not skew the date.
func forecastFull(input forecastInput) FullForecast {
	forecast := FullForecast{
		Status:              FullForecastStatusNotFillingUp,
		EstimatedFullAt:     nil,
		SampleCount:         len(input.Samples),
		RequiredSampleCount: forecastRequiredSamples,
	}

	if len(input.Samples) == 0 && input.Reading.Status == storages.SpaceReadingStatusUnavailable {
		forecast.Status = FullForecastStatusNotApplicable

		return forecast
	}

	if len(input.Samples) < forecastRequiredSamples {
		forecast.Status = FullForecastStatusCollecting

		return forecast
	}

	firstSampledAt := input.Samples[0].SampledAt

	usedShares := make([]trendPoint, 0, len(input.Samples))
	for _, sample := range input.Samples {
		usedShares = append(usedShares, trendPoint{
			X: sample.SampledAt.Sub(firstSampledAt).Seconds(),
			Y: float64(sample.UsedBytes) / float64(sample.TotalBytes),
		})
	}

	trend, isFitted := fitTrendLine(usedShares)
	if !isFitted || trend.Slope <= 0 {
		return forecast
	}

	secondsUntilFull := (1 - trend.Intercept) / trend.Slope
	if secondsUntilFull > forecastMaxHorizon.Seconds() {
		return forecast
	}

	estimatedFullAt := firstSampledAt.Add(time.Duration(secondsUntilFull * float64(time.Second)))
	if estimatedFullAt.Before(input.Now) {
		estimatedFullAt = input.Now
	}

	forecast.Status = FullForecastStatusFillingUp
	forecast.EstimatedFullAt = &estimatedFullAt

	return forecast
}
