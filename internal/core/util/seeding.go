package util

import (
	"os"
	"os/exec"
	"rootly-data-management-backend/internal/core/ports"
	"strings"
)

// RunDataSeeding executes the seeding script and returns true if seeding was performed
func RunDataSeeding(logger ports.Logger) bool {
	logger.Info("checking_if_data_seeding_is_needed")

	// Execute the seeding script
	cmd := exec.Command("./seed_data")
	cmd.Env = os.Environ()

	output, err := cmd.CombinedOutput()
	outputStr := string(output)

	// Log the output
	if len(outputStr) > 0 {
		lines := strings.Split(strings.TrimSpace(outputStr), "\n")
		for _, line := range lines {
			if strings.TrimSpace(line) != "" {
				logger.Info("seeder: %s", line)
			}
		}
	}

	if err != nil {
		logger.Info("seeding_skipped_or_failed")
		return false
	}

	logger.Info("data_seeding_completed_successfully")
	return true
}
