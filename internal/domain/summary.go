package domain

func StatusCounts(conjunction_jobs []ConjunctionJob) map[ConjunctionJobStatus]int {
	counts := make(map[ConjunctionJobStatus]int)
	for _, task := range conjunction_jobs {
		counts[task.Status]++
	}
	return counts
}
