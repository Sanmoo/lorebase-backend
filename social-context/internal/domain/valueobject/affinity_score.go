package valueobject

type AffinityScore struct {
	Score        float64
	CommonGenres []string
	CommonMedia  []string
}

func NewAffinityScore(score float64, commonGenres, commonMedia []string) AffinityScore {
	return AffinityScore{
		Score:        score,
		CommonGenres: commonGenres,
		CommonMedia:  commonMedia,
	}
}
