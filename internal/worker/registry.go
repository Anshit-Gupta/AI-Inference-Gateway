package worker

import (
	"fmt"
	"sync"
)

type Worker struct {
	ID      string
	URL     string
	Models  []string
	Healthy bool
}

type Registry struct {
	workers map[string]*Worker //pointer to the worker and not the worker itslef
	mu sync.RWMutex //each registry should have it's own mutex
}

func NewRegistry() *Registry {
	workerMap := make(map[string]*Worker)
	return &Registry{
		workers: workerMap,
	}
}

func (r *Registry) Register(worker *Worker) error { //registry must be a pointer passing by value won't let you mutate the map.
	if _, exist := r.workers[worker.ID]; exist != false {
		return fmt.Errorf("worker %q already exist ", worker.ID)
	}

	r.workers[worker.ID] = worker
	return nil
}

func (r *Registry) Get(id string) (*Worker, bool) {
	value, exit := r.workers[id]
	if !exit {
		return nil, false
	}

	return value, true

}

func (r *Registry) List() []*Worker {
	list := make([]*Worker, 0, len(r.workers)) //0-> current length

	for _, worker := range r.workers {
		list = append(list, worker)
	}

	return list
}
