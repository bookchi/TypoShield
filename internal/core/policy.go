package core

// SimilarPackage represents a potentially typosquatted package
type SimilarPackage struct {
	Package  string
	Internal string
	Score    float64
}

// Detect compares fetched packages with internal inventory
func Detect(internal []string, external []string, threshold float64) []SimilarPackage {
	var result []SimilarPackage
	for _, e := range external {
		for _, i := range internal {
			score := JaroWinkler(e, i)
			if score >= threshold && e != i {
				result = append(result, SimilarPackage{Package: e, Internal: i, Score: score})
			}
		}
	}
	return result
}
