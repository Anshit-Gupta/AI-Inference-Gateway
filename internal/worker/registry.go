package worker

import (
	"errors"
	"fmt"
	"log"
	"slices"
	"sync"
)

type Worker struct {
	ID             string
	URL            string
	Models         []string
	Healthy        bool
	ActiveRequests int
	Capacity       int
}

type Registry struct {
	workers map[string]*Worker //pointer to the worker and not the worker itslef
	mu      sync.RWMutex       //each registry should have it's own mutex
}

func NewRegistry() *Registry {
	workerMap := make(map[string]*Worker) //!!!!!!!!
	return &Registry{
		workers: workerMap,
	}
}

var ErrNotFound = errors.New("No worker supports the model")
var ErrNotHealthy = errors.New("Model exists, but no compatible worker is healthy")
var ErrAtCapacity = errors.New("All compatible healthy workers are busy")

func (r *Registry) Register(worker *Worker) error { //registry must be a pointer passing by value won't let you mutate the map.
	if _, exist := r.workers[worker.ID]; exist != false {
		return fmt.Errorf("worker %q already exist ", worker.ID)
	}

	r.workers[worker.ID] = worker
	return nil
}

func (r *Registry) Get(id string) (*Worker, bool) {
	value, exsit := r.workers[id]
	if !exsit {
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

func (r *Registry) Next(model string) (*Worker, error) {
	//getting a healthy worker with model as one it's workers
	r.mu.Lock()
	defer r.mu.Unlock()
	modelExists := false
	healthyWorkerExists := false

	var bestWorker *Worker

	for _, worker := range r.workers {

		if slices.Contains(worker.Models, model) {
			modelExists = true
			if worker.Healthy {
				healthyWorkerExists = true
				if worker.ActiveRequests < worker.Capacity {
					if bestWorker == nil || bestWorker.ActiveRequests > worker.ActiveRequests {

						bestWorker = worker

					}
				}

			}
		}

	}

	if bestWorker != nil {
		bestWorker.ActiveRequests++ //increment
		log.Printf("[ACQUIRE] %s | Active: %d",
			bestWorker.ID, bestWorker.ActiveRequests)
		return bestWorker, nil
	}
	if modelExists && healthyWorkerExists {
		return nil, ErrAtCapacity
	}
	if modelExists {
		return nil, ErrNotHealthy
	}
	return nil, ErrNotFound

}

// to decrement the active req
func (r *Registry) Release(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	worker, exist := r.workers[id]

	if exist && worker.ActiveRequests > 0 {
		worker.ActiveRequests--
		log.Printf("[RELEASE] %s | Active: %d",
			worker.ID, worker.ActiveRequests)
	}

}
