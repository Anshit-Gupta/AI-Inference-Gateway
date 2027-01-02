package worker

import (
	"errors"
	"fmt"
	"github.com/Anshit-Gupta/AI-Inference-Gateway/internal/metrics"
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

type WorkerSnapshot struct {
	ID             string  `json:"id"`
	Healthy        bool    `json:"healthy"`
	ActiveRequests int     `json:"activerequests"`
	Capacity       int     `json:"capacity"`
	Utilization    float64 `json:"utilization"`
}

type Registry struct {
	workers         map[string]*Worker //pointer to the worker and not the worker itslef
	mu              sync.RWMutex       //each registry should have it's own mutex
	notify          chan struct{}
	waitingRequests int
	maxWaiting      int
	prefixMap       map[[32]byte]string
	metrics         *metrics.Metrics
}

func NewRegistry(m *metrics.Metrics) *Registry {
	workerMap := make(map[string]*Worker) //!!!!!!!!

	return &Registry{
		workers:    workerMap,
		notify:     make(chan struct{}),
		maxWaiting: 10,
		prefixMap:  make(map[[32]byte]string),
		metrics:    m,
	}
}

var ErrNotFound = errors.New("No worker supports the model")
var ErrNotHealthy = errors.New("Model exists, but no compatible worker is healthy")
var ErrAtCapacity = errors.New("All compatible healthy workers are busy")
var ErrQueueFull = errors.New("Request Queue limit reached, try again later")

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

func (r *Registry) Next(model string, prefixKey *[32]byte) (*Worker, <-chan struct{}, error) {
	//getting a healthy worker with model as one it's workers
	r.mu.Lock()
	defer r.mu.Unlock()
	modelExists := false
	healthyWorkerExists := false

	//check if there is any prefix key
	if prefixKey != nil {
		id, exists := r.prefixMap[*prefixKey]
		if exists {
			w, e := r.workers[id]

			if e && w.Healthy == true && slices.Contains(w.Models, model) && w.Capacity > w.ActiveRequests {
				w.ActiveRequests++
				log.Printf("[ACQUIRE] %s | Active: %d | Prefix affinity",
					w.ID, w.ActiveRequests)
				r.metrics.PrefixAffinityHits.Add(1)
				return w, nil, nil
			}

		}
	}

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
		return bestWorker, nil, nil
	}
	if modelExists && healthyWorkerExists {
		return nil, r.notify, ErrAtCapacity //notification needed only when there is chance of waiting
	}
	if modelExists {
		return nil, nil, ErrNotHealthy
	}
	return nil, nil, ErrNotFound

}

// to decrement the active req
func (r *Registry) Release(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	worker, exist := r.workers[id]

	if exist && worker.ActiveRequests > 0 {
		worker.ActiveRequests--

		//worker is availabe
		close(r.notify)                //close the chan to awake all waiting goroutines
		r.notify = make(chan struct{}) //create a new one for subsequent waiting operations.

		log.Printf("[RELEASE] %s | Active: %d",
			worker.ID, worker.ActiveRequests)
	}

}

// worker metrics
func (r *Registry) Snapshot() []WorkerSnapshot {
	r.mu.RLock()
	defer r.mu.RUnlock()

	workersnap := make([]WorkerSnapshot, 0, len(r.workers))

	for _, worker := range r.workers {
		var utilization float64

		if worker.Capacity > 0 {
			utilization = float64(worker.ActiveRequests) /
				float64(worker.Capacity) * 100
		}

		workersnap = append(workersnap, WorkerSnapshot{
			ID:             worker.ID,
			Healthy:        worker.Healthy,
			ActiveRequests: worker.ActiveRequests,
			Capacity:       worker.Capacity,
			Utilization:    utilization,
		})
	}

	return workersnap
}
