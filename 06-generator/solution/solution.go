package solution

func From[T any](items ...T) <-chan T {
	out := make(chan T)
	go func() {
		defer close(out)
		for _, v := range items {
			out <- v
		}
	}()
	return out
}
