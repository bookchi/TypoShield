package core

import "math"

// jaroSimilarity calculates the Jaro distance between two strings.
func jaroSimilarity(s1, s2 string) float64 {
	if s1 == s2 {
		return 1
	}
	l1 := len(s1)
	l2 := len(s2)
	if l1 == 0 || l2 == 0 {
		return 0
	}
	matchDistance := int(math.Floor(math.Max(float64(l1), float64(l2))/2)) - 1
	if matchDistance < 0 {
		matchDistance = 0
	}
	s1Matches := make([]bool, l1)
	s2Matches := make([]bool, l2)
	matches := 0
	for i := 0; i < l1; i++ {
		start := int(math.Max(0, float64(i-matchDistance)))
		end := int(math.Min(float64(i+matchDistance+1), float64(l2)))
		for j := start; j < end; j++ {
			if s2Matches[j] {
				continue
			}
			if s1[i] != s2[j] {
				continue
			}
			s1Matches[i] = true
			s2Matches[j] = true
			matches++
			break
		}
	}
	if matches == 0 {
		return 0
	}
	t := 0
	k := 0
	for i := 0; i < l1; i++ {
		if !s1Matches[i] {
			continue
		}
		for k < l2 && !s2Matches[k] {
			k++
		}
		if k < l2 && s1[i] != s2[k] {
			t++
		}
		k++
	}
	transpositions := t / 2
	return (float64(matches)/float64(l1) + float64(matches)/float64(l2) + (float64(matches-transpositions) / float64(matches))) / 3
}

// JaroWinkler calculates the Jaro-Winkler similarity between two strings.
func JaroWinkler(s1, s2 string) float64 {
	jaro := jaroSimilarity(s1, s2)
	prefix := 0
	for i := 0; i < 4 && i < len(s1) && i < len(s2); i++ {
		if s1[i] == s2[i] {
			prefix++
		} else {
			break
		}
	}
	return jaro + float64(prefix)*0.1*(1-jaro)
}
