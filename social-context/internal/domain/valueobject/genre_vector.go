package valueobject

import "math"

type GenreVector map[string]int

func (a GenreVector) CosineSimilarity(b GenreVector) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}

	var dotProduct float64
	for genre, countA := range a {
		dotProduct += float64(countA) * float64(b[genre])
	}

	var magA, magB float64
	for _, c := range a {
		magA += float64(c) * float64(c)
	}
	for _, c := range b {
		magB += float64(c) * float64(c)
	}

	magA = math.Sqrt(magA)
	magB = math.Sqrt(magB)

	if magA == 0 || magB == 0 {
		return 0
	}

	return dotProduct / (magA * magB)
}
