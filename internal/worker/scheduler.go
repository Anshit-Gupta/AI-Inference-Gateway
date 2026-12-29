package worker

import "context"

func (r *Registry) Acquire(ctx context.Context, model string , prefixKey *[32]byte) (*Worker, error) {
	isWaiting := false
	for {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		selectedWorker, notify, err := r.Next(model,prefixKey)

		if err == nil {
			if ctx.Err() != nil {
				r.Release(selectedWorker.ID)
				return nil, ctx.Err()
			}

			return selectedWorker, nil
		}

		if err != ErrAtCapacity {

			return nil, err
		}

		if !isWaiting {
			if !r.TryEnterQueue() {
				return nil, ErrQueueFull
			}

			isWaiting = true
			defer r.LeaveQueue()
		}

		select {
		case <-notify:
			continue

		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

func (r *Registry) TryEnterQueue() bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.waitingRequests >= r.maxWaiting {
		return false
	}

	r.waitingRequests++
	return true

}

func (r *Registry) LeaveQueue() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.waitingRequests--

}
