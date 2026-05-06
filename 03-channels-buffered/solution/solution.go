package solution

func Batch[T any](in <-chan T, size int) <-chan []T {
	out := make(chan []T)
	go func() {
		defer close(out)
		buf := make([]T, 0, size)
		for v := range in {
			buf = append(buf, v)
			if len(buf) == size {
				out <- buf
				buf = make([]T, 0, size)
			}
		}
		if len(buf) > 0 {
			out <- buf
		}
	}()
	return out
}
