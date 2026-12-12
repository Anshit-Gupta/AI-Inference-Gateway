package worker

import "context"

func (r *Registry) Acquire(ctx context.Context, model string) (*Worker, error) {

	for {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		selectedWorker, notify, err := r.Next(model)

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

		select {
		case <-notify:
			continue

		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}
