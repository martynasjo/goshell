package jobs

import (
	"fmt"
	"slices"
	"sync"
)

const (
	Running = "Running"
	Done    = "Done"
)

type Job struct {
	Id      int
	Pids    []int
	Command string
	Status  string
}

type JobManager struct {
	mu      sync.Mutex
	jobs    []*Job
	usedIds map[int]bool
}

func NewJobManager() *JobManager {
	jm := &JobManager{
		jobs: make([]*Job, 0),
	}

	return jm
}

func (jm *JobManager) Add(command string, pids []int) *Job {
	jm.mu.Lock()
	defer jm.mu.Unlock()

	job := &Job{
		Id:      jm.getLowestFreeId(),
		Pids:    pids,
		Command: command,
		Status:  Running,
	}

	jm.jobs = append(jm.jobs, job)

	return job
}

func (jm *JobManager) Remove(id int) {
	jm.mu.Lock()
	defer jm.mu.Unlock()

	for i, job := range jm.jobs {
		if job.Id == id {
			jm.jobs = append(jm.jobs[:i], jm.jobs[i+1:]...)
			return
		}
	}
}

func (jm *JobManager) List() []Job {
	jm.mu.Lock()
	defer jm.mu.Unlock()

	results := make([]Job, len(jm.jobs))

	for i, job := range jm.jobs {
		results[i] = *job
	}

	slices.SortFunc(results, func(a, b Job) int {
		return a.Id - b.Id
	})

	return results
}

func (jm *JobManager) Reap() {
	jm.mu.Lock()
	defer jm.mu.Unlock()

	var remaining []*Job

	for _, job := range jm.jobs {
		if job.Status != Done {
			remaining = append(remaining, job)
		}
	}

	jm.jobs = remaining
}

func (jm *JobManager) SetStatus(id int, status string) {
	jm.mu.Lock()
	defer jm.mu.Unlock()

	for _, job := range jm.jobs {
		if job.Id == id {
			job.Status = status
			return
		}
	}
}

func (jm *JobManager) getLowestFreeId() int {
	usedIds := make(map[int]bool, len(jm.jobs))
	for _, job := range jm.jobs {
		usedIds[job.Id] = true
	}

	candidateId := 1
	for usedIds[candidateId] {
		candidateId++
	}

	return candidateId
}

func FormatJob(job Job, indicator rune) string {
	return fmt.Sprintf("[%d]%c  %-24s%s\n", job.Id, indicator, job.Status, job.Command)
}

func GetIndicator(i, total int) rune {
	switch i {
	case total - 1:
		return '+'
	case total - 2:
		return '-'
	default:
		return ' '
	}
}
