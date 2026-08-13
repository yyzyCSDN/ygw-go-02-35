package lookup

func Find(names []string, query string) bool {
	for _, v := range names {
		if v == query {
			return true
		}
	}
	return false
}
