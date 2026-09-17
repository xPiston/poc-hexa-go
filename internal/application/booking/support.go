package bookingapp

import "time"

// parseFlexibleTime traduit une date scalaire (ISO 8601, avec ou sans offset)
// recue d'un adapter primaire en time.Time. Une date sans offset est
// consideree UTC.
func parseFlexibleTime(value string) (time.Time, error) {
	layouts := []string{
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006-01-02 15:04:05",
		"2006-01-02T15:04",
	}

	var lastErr error
	for _, layout := range layouts {
		t, err := time.Parse(layout, value)
		if err == nil {
			if layout != time.RFC3339 {
				t = t.UTC()
			}
			return t, nil
		}
		lastErr = err
	}
	return time.Time{}, lastErr
}
