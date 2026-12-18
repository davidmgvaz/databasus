package overview

type trendPoint struct {
	X float64
	Y float64
}

type trendLine struct {
	Intercept float64
	Slope     float64
}

// fitTrendLine is an ordinary least squares fit. It answers false when fewer than two points have
// different X, because the fit is undefined then.
func fitTrendLine(points []trendPoint) (trendLine, bool) {
	if len(points) < 2 {
		return trendLine{}, false
	}

	var sumX, sumY float64
	for _, point := range points {
		sumX += point.X
		sumY += point.Y
	}

	meanX := sumX / float64(len(points))
	meanY := sumY / float64(len(points))

	var covariance, varianceX float64
	for _, point := range points {
		deviationX := point.X - meanX
		covariance += deviationX * (point.Y - meanY)
		varianceX += deviationX * deviationX
	}

	if varianceX == 0 {
		return trendLine{}, false
	}

	slope := covariance / varianceX

	return trendLine{Intercept: meanY - slope*meanX, Slope: slope}, true
}
