package dispatcher

type Dispatcher interface {
	Dispatch(data []byte)
}
