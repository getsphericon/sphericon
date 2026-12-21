package resources

import "time"

func topicChoiceArchived(archivedAt *time.Time) bool {
	return archivedAt != nil
}
