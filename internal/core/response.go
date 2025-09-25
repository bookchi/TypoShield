package core

import "fmt"

// HandleAlerts processes typosquatting alerts
func HandleAlerts(similar []SimilarPackage) {
	for _, s := range similar {
		fmt.Printf("[ALERT] package %s is similar to internal %s (%.2f)\n", s.Package, s.Internal, s.Score)
		// TODO: integrate with bot, ticketing and dashboard
	}
}
