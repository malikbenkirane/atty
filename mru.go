package main

// pickMRU returns the window whose title holds the newest matching entry
// in rec (ranked MRU order as produced by MostRecent). Entries whose
// title no longer belongs to a live window are skipped.
func pickMRU(windows []window, rec []titleAccess) (window, bool) {
	for _, ta := range rec {
		for _, w := range windows {
			if w.title == ta.title {
				return w, true
			}
		}
	}
	return window{}, false
}
