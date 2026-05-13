package solution

type Counter struct {
	incCh chan struct{}
	getCh chan chan int
	done  chan struct{}
}

func NewCounter() *Counter {
	c := &Counter{
		incCh: make(chan struct{}),
		getCh: make(chan chan int),
		done:  make(chan struct{}),
	}
	go c.loop()
	return c
}

func (c *Counter) loop() {
	n := 0
	for {
		select {
		case <-c.incCh:
			n++
		case reply := <-c.getCh:
			reply <- n
		case <-c.done:
			return
		}
	}
}

func (c *Counter) Inc() { c.incCh <- struct{}{} }

func (c *Counter) Value() int {
	reply := make(chan int, 1)
	c.getCh <- reply
	return <-reply
}

func (c *Counter) Close() { close(c.done) }
