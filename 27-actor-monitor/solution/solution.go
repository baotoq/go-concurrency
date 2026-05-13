package solution

import "context"

func Supervise(ctx context.Context, work func(ctx context.Context)) int {
	n := 0
	for ctx.Err() == nil {
		n++
		work(ctx)
	}
	return n
}
