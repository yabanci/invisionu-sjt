package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	"invisionu-sjt/qa/checks"
)

func main() {
	baseURL := flag.String("url", "http://localhost:8080", "API base URL")
	adminEmail := flag.String("admin-email", "admin@invisionu.kz", "Admin email")
	adminPass := flag.String("admin-pass", "admin123", "Admin password")
	verbose := flag.Bool("v", false, "Verbose output")
	jsonOutput := flag.Bool("json", false, "JSON output")
	flag.Parse()

	runner := checks.NewRunner(*baseURL, *adminEmail, *adminPass, *verbose)

	fmt.Println("╔══════════════════════════════════════════╗")
	fmt.Println("║   inVision U — Automated QA Suite        ║")
	fmt.Printf("║   Target: %-31s║\n", *baseURL)
	fmt.Printf("║   Time:   %-31s║\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Println("╚══════════════════════════════════════════╝")
	fmt.Println()

	// Run all check suites (order matters — rate limit test LAST to avoid quota consumption)
	runner.RunSuite("Health & Connectivity", checks.HealthChecks)
	runner.RunSuite("Security Headers", checks.SecurityHeaderChecks)
	runner.RunSuite("Authentication & Security", checks.AuthChecks)
	runner.RunSuite("API Contract Shapes", checks.ContractChecks)
	runner.RunSuite("Authorization & IDOR", checks.AuthzChecks)
	runner.RunSuite("Full Candidate Flow (E2E)", checks.CandidateFlowChecks)
	runner.RunSuite("Input Validation", checks.ValidationChecks)
	runner.RunSuite("Admin Features", checks.AdminChecks)
	runner.RunSuite("Edge Cases & Stress", checks.EdgeCaseChecks)
	runner.RunSuite("Rate Limiting", checks.RateLimitChecks) // Must be last — consumes auth quota

	// Print results
	fmt.Println()
	report := runner.Report()

	if *jsonOutput {
		j, _ := json.MarshalIndent(report, "", "  ")
		fmt.Println(string(j))
	} else {
		runner.PrintReport()
	}

	if report.Failed > 0 {
		os.Exit(1)
	}
}
